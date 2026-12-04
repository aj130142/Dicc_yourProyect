//go:build limits

package index

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf8"
)

// syntheticRoot genera un proyecto determinista con un concepto y N archivos
// de M claves cada uno. Semilla conceptual fija: el contenido no varía.
func syntheticRoot(t testing.TB, archivos, clavesPorArchivo int) string {
	t.Helper()
	root := t.TempDir()
	toml := "[VOL]\ndesc = \"Dominio de volumen\"\n\n" +
		"[VOL.SYN]\ndesc = \"Subdominio sintético\"\n\n" +
		"[VOL.SYN.CONC]\ndesc = \"Concepto sintético\"\nmax_fichas = 1000000\nmax_lineas = 10000000\n"
	if err := os.WriteFile(filepath.Join(root, "dicc.toml"), []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	for f := 0; f < archivos; f++ {
		var b strings.Builder
		b.WriteString("package main\n\n")
		for k := 0; k < clavesPorArchivo; k++ {
			fmt.Fprintf(&b, "//dicc:key VOL.SYN.CONC.K%03d%03d\n", f, k)
			fmt.Fprintf(&b, "//dicc:desc Descripción sintética del archivo %03d clave %03d\n", f, k)
			fmt.Fprintf(&b, "func F%03d%03d() {}\n\n", f, k)
		}
		p := filepath.Join(root, "src", fmt.Sprintf("f%03d.go", f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// Suite B — volumen: miles de claves en cientos de archivos, sin panic y con
// resultado determinista.
func TestLimitsVolumenMiles(t *testing.T) {
	root := syntheticRoot(t, 200, 10) // 2000 claves
	res, err := Check(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Project.Keys) != 2000 {
		t.Fatalf("claves = %d, quería 2000", len(res.Project.Keys))
	}
	if len(res.Diagnostics) != 0 {
		t.Fatalf("diagnósticos inesperados: %v", res.Diagnostics)
	}
	if len(res.Generated) != 1 {
		t.Fatalf("archivos generados = %d, quería 1", len(res.Generated))
	}
	if n := strings.Count(res.Generated["dicc/VOL/SYN/CONC.md"], "## VOL.SYN.CONC.K"); n != 2000 {
		t.Fatalf("fichas renderizadas = %d, quería 2000", n)
	}

	res2, err := Check(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(res2.Diagnostics, res.Diagnostics) {
		t.Fatalf("diagnósticos no deterministas: %+v vs %+v", res.Diagnostics, res2.Diagnostics)
	}
	for ruta, contenido := range res.Generated {
		if res2.Generated[ruta] != contenido {
			t.Fatalf("generado no determinista en %s", ruta)
		}
	}
}

// Suite B — D112 de punta a punta: una ruta generada >200 runas debe salir
// desde Project/Check, no solo desde el helper rutasLargas.
func TestLimitsD112EndToEnd(t *testing.T) {
	a := strings.Repeat("a", 64)
	b := strings.Repeat("b", 64)
	c := strings.Repeat("c", 64)
	root := t.TempDir()
	toml := fmt.Sprintf("[%s]\ndesc=\"dominio\"\n\n[%s.%s]\ndesc=\"subdominio\"\n\n[%s.%s.%s]\ndesc=\"concepto\"\n", a, a, b, a, b, c)
	if err := os.WriteFile(filepath.Join(root, "dicc.toml"), []byte(toml), 0o644); err != nil {
		t.Fatal(err)
	}
	src := fmt.Sprintf("package main\n\n//dicc:key %s.%s.%s.X\n//dicc:desc Descripción suficientemente larga\nfunc X() {}\n", a, b, c)
	p := filepath.Join(root, "src", "main.go")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Check(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	d112 := 0
	for _, d := range res.Diagnostics {
		if d.Code == "D112" {
			d112++
		}
	}
	if d112 != 1 {
		t.Fatalf("D112 = %d, quería 1 (diags=%v)", d112, res.Diagnostics)
	}
	if len(res.Generated) != 1 {
		t.Fatalf("generados = %d, quería 1", len(res.Generated))
	}
	for ruta := range res.Generated {
		if n := utf8.RuneCountInString(ruta); n <= 200 {
			t.Fatalf("ruta generada con %d runas, quería >200: %q", n, ruta)
		}
	}
}

// Suite B — desc de 1 MiB en una sola línea.
func TestLimitsDescMegabyte(t *testing.T) {
	desc := strings.Repeat("x", 1<<20)
	src := "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n//dicc:desc " + desc + "\nfunc F() {}\n"
	fm := parseSnippet(t, src)
	k := keyByID(t, fm, "DOM.SUB.CORE.UNO")
	if len(k.Desc) != 1<<20 {
		t.Fatalf("desc = %d bytes, quería %d", len(k.Desc), 1<<20)
	}
	for _, d := range fm.Diagnostics {
		if d.Code == "D018" {
			t.Fatalf("D018 con desc grande: %+v", d)
		}
	}
}

// Suite B — miles de notas/deps en una misma key.
func TestLimitsMuchasNotasYDeps(t *testing.T) {
	var b strings.Builder
	b.WriteString("package main\n\n//dicc:key DOM.SUB.CORE.UNO\n//dicc:desc Descripción suficientemente larga\n")
	for i := 0; i < 2000; i++ {
		fmt.Fprintf(&b, "//dicc:nota nota número %04d\n", i)
	}
	b.WriteString("//dicc:deps DOM.SUB.CORE.UNO, DOM.SUB.CORE.UNO, DOM.SUB.CORE.UNO\n")
	b.WriteString("func F() {}\n")
	fm := parseSnippet(t, b.String())
	k := keyByID(t, fm, "DOM.SUB.CORE.UNO")
	if len(k.Notas) != 2000 {
		t.Fatalf("notas = %d, quería 2000", len(k.Notas))
	}
	if len(k.Deps) != 3 {
		t.Fatalf("deps = %v, quería 3 entradas crudas", k.Deps)
	}
	_, diags := Aggregate(map[string]*FileModel{"a.go": fm})
	d106 := 0
	for _, d := range diags {
		if d.Code == "D106" {
			d106++
		}
	}
	if d106 != 1 {
		t.Fatalf("D106 = %d, quería 1 (diags=%v)", d106, diags)
	}
}

// Suite B — find sobre miles de claves.
func TestLimitsFindVolumen(t *testing.T) {
	root := syntheticRoot(t, 100, 10) // 1000 claves
	res, err := Load(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	got := FindKeys(res.Project, "k000")
	if len(got) != 10 {
		t.Fatalf("coincidencias = %d, quería 10", len(got))
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].ID > got[i].ID {
			t.Fatalf("FindKeys no ordenado: %s > %s", got[i-1].ID, got[i].ID)
		}
	}
}
