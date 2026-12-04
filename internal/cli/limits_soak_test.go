//go:build limits

package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// Iteraciones del soak. Uso:
//
//	go test -tags limits ./internal/cli -run '^TestSoak$' -soak.iters=50
var soakIters = flag.Int("soak.iters", 10, "iteraciones de check+index en TestSoak")

func soakRoot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	toml := "[SOAK]\ndesc = \"Dominio de soak\"\n\n" +
		"[SOAK.SYN]\ndesc = \"Subdominio de soak\"\n\n" +
		"[SOAK.SYN.CONC]\ndesc = \"Concepto de soak\"\nmax_fichas = 1000000\nmax_lineas = 10000000\n"
	cliWrite(t, root, "dicc.toml", toml)
	for f := 0; f < 40; f++ {
		var b strings.Builder
		b.WriteString("package main\n\n")
		for k := 0; k < 10; k++ {
			fmt.Fprintf(&b, "//dicc:key SOAK.SYN.CONC.K%03d%03d\n", f, k)
			fmt.Fprintf(&b, "//dicc:desc Descripción de soak del archivo %03d clave %03d\n", f, k)
			fmt.Fprintf(&b, "func F%03d%03d() {}\n\n", f, k)
		}
		cliWrite(t, root, fmt.Sprintf("src/f%03d.go", f), b.String())
	}
	return root
}

func countFDs(t *testing.T) int {
	t.Helper()
	if runtime.GOOS != "linux" {
		return -1
	}
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		return -1
	}
	return len(entries)
}

// Suite B — soak: N iteraciones de check+index sobre un proyecto mediano.
// Invariantes: exit codes estables, dicc/ idéntico byte a byte, cache válido,
// sin fugas de descriptores y sin temporales huérfanos.
func TestSoak(t *testing.T) {
	if *soakIters < 1 {
		t.Fatalf("-soak.iters debe ser >= 1, es %d", *soakIters)
	}
	if testing.Short() {
		t.Skip("soak omitido en -short")
	}
	root := soakRoot(t)

	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 0 {
		t.Fatalf("index inicial: code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.HasSuffix(out, "dicc/: 1 escritos, 0 sin cambios\n") {
		t.Fatalf("index inicial stdout = %q", out)
	}
	base := cliTree(t, filepath.Join(root, "dicc"))
	fdAntes := countFDs(t)

	for i := 0; i < *soakIters; i++ {
		if code, out, errOut := cliRun(t, "check", "--root", root); code != 0 {
			t.Fatalf("iter %d check: code=%d out=%q err=%q", i, code, out, errOut)
		}
		code, out, errOut = cliRun(t, "index", "--root", root)
		if code != 0 {
			t.Fatalf("iter %d index: code=%d out=%q err=%q", i, code, out, errOut)
		}
		if !strings.HasSuffix(out, "dicc/: 0 escritos, 1 sin cambios\n") {
			t.Fatalf("iter %d index stdout = %q", i, out)
		}
		if got := cliTree(t, filepath.Join(root, "dicc")); !reflect.DeepEqual(got, base) {
			t.Fatalf("iter %d: dicc/ cambió byte a byte", i)
		}
		b, err := os.ReadFile(filepath.Join(root, ".dicc-cache", "model.json"))
		if err != nil {
			t.Fatalf("iter %d: cache ausente: %v", i, err)
		}
		var v map[string]any
		if err := json.Unmarshal(b, &v); err != nil {
			t.Fatalf("iter %d: cache corrupto: %v", i, err)
		}
	}

	cuerpo := func(desc string) string {
		return "package main\n\n//dicc:key SOAK.SYN.CONC.EXTRA\n//dicc:desc " + desc + "\nfunc EXTRA() {}\n"
	}
	mutaciones := []struct {
		name string
		do   func()
	}{
		{"agregar", func() { cliWrite(t, root, "src/extra.go", cuerpo("Descripción agregada")) }},
		{"modificar", func() { cliWrite(t, root, "src/extra.go", cuerpo("Descripción modificada")) }},
		{"eliminar", func() {
			if err := os.Remove(filepath.Join(root, "src", "extra.go")); err != nil {
				t.Fatal(err)
			}
		}},
	}
	for _, m := range mutaciones {
		m.do()
		code, out, errOut := cliRun(t, "index", "--root", root)
		if code != 0 || errOut != "" {
			t.Fatalf("mutación %s: code=%d out=%q err=%q", m.name, code, out, errOut)
		}
		if !strings.HasSuffix(out, "dicc/: 1 escritos, 0 sin cambios\n") {
			t.Fatalf("mutación %s: stdout=%q", m.name, out)
		}
		code, out, errOut = cliRun(t, "index", "--root", root)
		if code != 0 || errOut != "" || !strings.HasSuffix(out, "dicc/: 0 escritos, 1 sin cambios\n") {
			t.Fatalf("mutación %s no estabilizó: code=%d out=%q err=%q", m.name, code, out, errOut)
		}
	}
	if got := cliTree(t, filepath.Join(root, "dicc")); !reflect.DeepEqual(got, base) {
		t.Fatalf("tras agregar/modificar/eliminar, dicc/ no volvió a la base")
	}

	if fdAntes >= 0 {
		if fdDespues := countFDs(t); fdDespues > fdAntes {
			t.Fatalf("fuga de descriptores: %d → %d", fdAntes, fdDespues)
		}
	}

	for _, dir := range []string{filepath.Join(root, "dicc"), filepath.Join(root, ".dicc-cache")} {
		huerfanos := 0
		err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				name := d.Name()
				if strings.HasPrefix(name, ".dicc-tmp-") ||
					(strings.HasPrefix(name, "model-") && strings.HasSuffix(name, ".tmp")) {
					huerfanos++
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if huerfanos != 0 {
			t.Fatalf("temporales huérfanos en %s tras soak: %d", dir, huerfanos)
		}
	}
}
