package index

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func formatoLinea(d Diagnostic) string {
	var b strings.Builder
	if d.File != "" {
		b.WriteString(d.File)
		if d.Line > 0 {
			fmt.Fprintf(&b, ":%d", d.Line)
		}
		b.WriteString(": ")
	}
	fmt.Fprintf(&b, "%s %s: %s", d.Severity, d.Code, d.Message)
	return b.String()
}

func formatDiagnostics(ds []Diagnostic) string {
	var b strings.Builder
	for _, d := range ds {
		b.WriteString(formatoLinea(d))
		b.WriteString("\n")
	}
	return b.String()
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func escribirArchivos(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const taxErrCore = `[DOM.SUB.CORE]
desc = "Concepto de prueba suficientemente largo"
`

const srcErrKey = `package main

//dicc:key DOM.SUB.CORE.X
//dicc:desc Descripcion suficientemente larga
func X() {}
`

func TestLoadParaleloDeterminista(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"dicc.toml": taxErrCore,
	}
	for i := 0; i < minParallelFiles; i++ {
		files[fmt.Sprintf("src/f%03d.go", i)] = fmt.Sprintf(
			"package main\n\n//dicc:key DOM.SUB.CORE.K%03d\n//dicc:desc Descripcion suficientemente larga %03d\nfunc F%03d() {}\n",
			i, i, i)
	}
	escribirArchivos(t, root, files)

	r1, err := Load(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(r1.Project.Keys) != minParallelFiles {
		t.Fatalf("claves = %d, quería %d", len(r1.Project.Keys), minParallelFiles)
	}
	r2, err := Load(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r1.Project.Keys, r2.Project.Keys) {
		t.Fatal("el parseo paralelo no es determinista")
	}
	if !reflect.DeepEqual(r1.Diagnostics, r2.Diagnostics) {
		t.Fatal("diagnósticos no deterministas")
	}
}

func TestErrores(t *testing.T) {
	base := filepath.Join("..", "..", "testdata", "errores")
	ents, err := os.ReadDir(base)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		t.Run(e.Name(), func(t *testing.T) {
			fixture := filepath.Join(base, e.Name())
			want, err := os.ReadFile(filepath.Join(fixture, "expected.txt"))
			if err != nil {
				t.Fatalf("expected.txt: %v", err)
			}
			tmp := t.TempDir()
			copyTree(t, fixture, tmp)

			opts := Options{NoCache: true}
			if e.Name() == "D110" {
				opts.NoCache = false
			}
			res, err := Check(tmp, opts)
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			got := formatDiagnostics(res.Diagnostics)
			if got != string(want) {
				t.Fatalf("diagnósticos = %q, quería %q", got, string(want))
			}
		})
	}
}

func TestErroresD111(t *testing.T) {
	root := t.TempDir()
	var src strings.Builder
	src.WriteString("package main\n\n")
	src.WriteString("//dicc:key DOM.SUB.CORE.K000\n//dicc:desc Descripcion suficientemente larga\nfunc K000() {}\n\n")
	for i := 0; i < 50; i++ {
		fmt.Fprintf(&src, "//dicc:key DOM.SUB.CORE.K%03d.ITEM\n//dicc:desc Descripcion suficientemente larga\nfunc K%03d() {}\n\n", i, i+1)
	}
	escribirArchivos(t, root, map[string]string{
		"src/main.go": src.String(),
		"dicc.toml":   taxErrCore,
	})
	res, err := Check(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := codes(res.Diagnostics); !reflect.DeepEqual(got, []string{"D111"}) {
		t.Fatalf("diagnósticos = %v, quería [D111]", got)
	}
	d := res.Diagnostics[0]
	if d.Severity != Warning || d.File != taxonomyFile || d.Line != 0 ||
		d.Message != `concepto "DOM.SUB.CORE" supera umbral y no tiene segmento para partir` {
		t.Errorf("D111 = %+v", d)
	}
}

func TestErroresD112(t *testing.T) {
	largo := strings.Repeat("a", 64)
	tax := "[" + largo + "." + strings.Repeat("b", 64) + "." + strings.Repeat("c", 64) + "]\n" +
		"desc = \"Concepto de prueba suficientemente largo\"\n" +
		"archivo = \"" + strings.Repeat("d", 64) + "\"\n"
	root := t.TempDir()
	escribirArchivos(t, root, map[string]string{
		"src/main.go": "package main\n\n//dicc:key " + largo + "." + strings.Repeat("b", 64) + "." + strings.Repeat("c", 64) + ".X\n" +
			"//dicc:desc Descripcion suficientemente larga\nfunc X() {}\n",
		"dicc.toml": tax,
	})
	res, err := Check(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := codes(res.Diagnostics); !reflect.DeepEqual(got, []string{"D112"}) {
		t.Fatalf("diagnósticos = %v, quería [D112]", got)
	}
	d := res.Diagnostics[0]
	if d.Severity != Warning || d.File != "dicc/"+largo+"/"+strings.Repeat("b", 64)+"/"+strings.Repeat("d", 64)+".md" {
		t.Errorf("D112 = %+v", d)
	}
}

func TestCheckSinDiccToml(t *testing.T) {
	root := t.TempDir()
	escribirArchivos(t, root, map[string]string{"src/main.go": srcErrKey})
	res, err := Check(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := codes(res.Diagnostics); !reflect.DeepEqual(got, []string{"D011"}) {
		t.Fatalf("diagnósticos = %v, quería [D011]", got)
	}
	if res.Diagnostics[0].Message != "dicc.toml no encontrado" {
		t.Errorf("D011-A = %+v", res.Diagnostics[0])
	}
}

func TestCheckDiccTomlVacioConClaves(t *testing.T) {
	root := t.TempDir()
	escribirArchivos(t, root, map[string]string{
		"src/main.go": srcErrKey,
		"dicc.toml":   "",
	})
	res, err := Check(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := codes(res.Diagnostics); !reflect.DeepEqual(got, []string{"D011"}) {
		t.Fatalf("diagnósticos = %v, quería [D011]", got)
	}
	if res.Diagnostics[0].Message != "dicc.toml está vacío y el código tiene 1 claves" {
		t.Errorf("D011-B = %+v", res.Diagnostics[0])
	}
}

func TestCheckCombinaEtapas(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"dicc.toml": taxErrCore,
		"src/main.go": "package main\n\n" +
			"//go:embed noexiste.txt\nvar _ = 0\n\n" +
			"//dicc:key DOM.SUB.CORE.X\n//dicc:desc Descripcion suficientemente larga\n//dicc:asset noexiste.txt\nfunc X() {}\n\n" +
			"//dicc:key DOM.SUB.OTRO.Y\n//dicc:desc Descripcion suficientemente larga\nfunc Y() {}\n",
	}
	escribirArchivos(t, root, files)
	res, err := Check(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if got := codes(res.Diagnostics); !reflect.DeepEqual(got, []string{"D010", "D013"}) {
		t.Fatalf("diagnósticos = %v, quería [D010 D013]", got)
	}
}

func TestCheckNoEscribe(t *testing.T) {
	root := t.TempDir()
	escribirArchivos(t, root, map[string]string{"src/main.go": srcErrKey})
	if _, err := Check(root, Options{NoCache: true}); err != nil {
		t.Fatal(err)
	}
	for _, prohibido := range []string{"dicc", ".dicc-cache"} {
		if _, err := os.Stat(filepath.Join(root, prohibido)); err == nil {
			t.Errorf("Check creó %s", prohibido)
		}
	}
}

func TestLoadRootInvalido(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "no-existe"), Options{NoCache: true}); err == nil {
		t.Fatal("Load con root inexistente no dio error")
	}
	if _, err := Check(t.TempDir(), Options{NoCache: true}); err != nil {
		t.Errorf("Check con root vacío: %v", err)
	}
}

func TestCheckDeterminismo(t *testing.T) {
	root := t.TempDir()
	escribirArchivos(t, root, map[string]string{
		"src/main.go": "package main\n\n//dicc:key DOM.SUB.OTRO.Y\n//dicc:desc Descripcion suficientemente larga\nfunc Y() {}\n",
		"dicc.toml":   taxErrCore,
	})
	r1, err := Check(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := Check(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r1.Diagnostics, r2.Diagnostics) {
		t.Fatalf("diagnósticos difieren:\n%+v\n%+v", r1.Diagnostics, r2.Diagnostics)
	}
	if !reflect.DeepEqual(r1.Generated, r2.Generated) {
		t.Fatalf("generated difiere:\n%+v\n%+v", r1.Generated, r2.Generated)
	}
}
