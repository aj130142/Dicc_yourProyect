//go:build limits

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func prepararRootConcurrente(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	escribir(t, root, "dicc.toml", "[DOM]\ndesc=\"Dominio\"\n\n[DOM.SUB]\ndesc=\"Subdominio\"\n\n[DOM.SUB.CORE]\ndesc=\"Concepto\"\n")
	escribir(t, root, "src/main.go", `package main

//dicc:key DOM.SUB.CORE.ALFA
//dicc:desc Descripción suficientemente larga
func ALFA() {}
`)
	return root
}

func arbol(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Suite B — concurrencia real entre procesos: 6 `dicc index` simultáneos sobre
// la misma raíz. Ninguno debe fallar ni dejar cache/dicc/ corruptos.
func TestLimitsProcesosConcurrentes(t *testing.T) {
	bin := diccBinary(t)
	root := prepararRootConcurrente(t)

	const n = 6
	type proceso struct {
		cmd *exec.Cmd
		out bytes.Buffer
		err bytes.Buffer
	}
	procesos := make([]proceso, n)
	for i := range procesos {
		c := exec.Command(bin, "index", "--root", root)
		c.Stdout = &procesos[i].out
		c.Stderr = &procesos[i].err
		if err := c.Start(); err != nil {
			t.Fatalf("start %d: %v", i, err)
		}
		procesos[i].cmd = c
	}
	for i := range procesos {
		p := &procesos[i]
		if err := p.cmd.Wait(); err != nil {
			t.Errorf("proceso %d: %v (stderr=%q)", i, err, p.err.String())
			continue
		}
		if p.err.Len() != 0 {
			t.Errorf("proceso %d: stderr=%q", i, p.err.String())
		}
		if !strings.Contains(p.out.String(), "dicc/:") || !strings.Contains(p.out.String(), "sin cambios") {
			t.Errorf("proceso %d: stdout inesperado=%q", i, p.out.String())
		}
	}

	b, err := os.ReadFile(filepath.Join(root, ".dicc-cache", "model.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("cache corrupto tras procesos concurrentes: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "dicc", "DOM", "SUB", "CORE.md")); err != nil {
		t.Fatalf("dicc/ incompleto: %v", err)
	}

	esperado := prepararRootConcurrente(t)
	if code, out, errOut := ejecutar(t, bin, "index", "--root", esperado); code != 0 {
		t.Fatalf("index de referencia: code=%d out=%q err=%q", code, out, errOut)
	}
	got := arbol(t, filepath.Join(root, "dicc"))
	want := arbol(t, filepath.Join(esperado, "dicc"))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("dicc/ no coincide con la referencia:\ngot=%#v\nwant=%#v", got, want)
	}
	for _, dir := range []string{filepath.Join(root, "dicc"), filepath.Join(root, ".dicc-cache")} {
		err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			name := d.Name()
			if strings.HasPrefix(name, ".dicc-tmp-") ||
				(strings.HasPrefix(name, "model-") && strings.HasSuffix(name, ".tmp")) {
				return &os.PathError{Op: "temporal", Path: p, Err: os.ErrExist}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
