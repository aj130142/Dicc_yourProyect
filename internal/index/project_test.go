package index

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func modConcept(t *Taxonomy, dom, sub, con string, fn func(*Concepto)) {
	d := t.Dominios[dom]
	s := d.Subdominios[sub]
	c := s.Conceptos[con]
	fn(&c)
	s.Conceptos[con] = c
	d.Subdominios[sub] = s
	t.Dominios[dom] = d
}

func TestEscaparCelda(t *testing.T) {
	casos := []struct{ in, want string }{
		{"v|1", `v\|1`},
		{"desc | pipe", `desc \| pipe`},
		{`a\b`, `a\\b`},
		{`a\|b`, `a\\\|b`},
	}
	for _, c := range casos {
		if got := escaparCelda(c.in); got != c.want {
			t.Errorf("escaparCelda(%q) = %q, quería %q", c.in, got, c.want)
		}
	}
}

func TestProjectRenderCompleto(t *testing.T) {
	tax := taxCon("DOM.SUB.CON")
	modConcept(tax, "DOM", "SUB", "CON", func(c *Concepto) {
		c.Desc = "Concepto"
		c.Archivo = "custom"
	})
	ks := []Key{
		{
			ID:     "DOM.SUB.CON.ALFA",
			Desc:   "Primera descripción suficientemente larga",
			Estado: "hecho",
			Fase:   "beta",
			Notas:  []string{"nota uno", "nota dos"},
			Deps:   []string{"X.Y.Z.W"},
			Assets: []string{"docs/a.txt"},
			Origin: Origin{File: "a.go", Symbol: "Alfa", Line: 10},
		},
		{
			ID:     "DOM.SUB.CON.BETA",
			Desc:   "Segunda",
			Origin: Origin{File: "b.go", Line: 20},
		},
	}
	p := valProject(ks...)
	p.Vars = []Var{
		{KeyID: "DOM.SUB.CON.ALFA", Name: "v|1", Desc: "desc | pipe", Origin: Origin{File: "a.go", Line: 11}},
		{KeyID: "DOM.SUB.CON.BETA", Name: "w", Desc: "otra", Origin: Origin{File: "a.go", Line: 5}},
	}

	m, diags := Project(p, tax)
	if len(diags) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", diags)
	}
	if len(m) != 1 {
		t.Fatalf("archivos = %v, quería uno", m)
	}
	ruta := "dicc/DOM/SUB/custom.md"
	want := "# Concepto\n\n" +
		"<!-- autogenerado por dicc; no editar a mano -->\n\n" +
		"## DOM.SUB.CON.ALFA\n\n" +
		"Primera descripción suficientemente larga\n\n" +
		"- **Estado:** hecho\n" +
		"- **Fase:** beta\n" +
		"- **Notas:**\n  - nota uno\n  - nota dos\n" +
		"- **Dependencias:** X.Y.Z.W\n" +
		"- **Assets:** docs/a.txt\n" +
		"- **Origen:** a.go → Alfa\n" +
		"\n### Variables\n\n| Nombre | Descripción |\n|---|---|\n| v\\|1 | desc \\| pipe |\n" +
		"\n---\n\n" +
		"## DOM.SUB.CON.BETA\n\n" +
		"Segunda\n\n" +
		"- **Origen:** b.go\n" +
		"\n### Variables\n\n| Nombre | Descripción |\n|---|---|\n| w | otra |\n" +
		"\n---\n"
	got, ok := m[ruta]
	if !ok {
		t.Fatalf("falta %s en %+v", ruta, m)
	}
	if got != want {
		t.Fatalf("contenido distinto:\n--- real ---\n%q\n--- esperado ---\n%q", got, want)
	}
	if strings.HasSuffix(got, "\n\n") || !strings.HasSuffix(got, "\n") {
		t.Errorf("fin de archivo incorrecto: %q", got[len(got)-5:])
	}
}

func TestProjectTituloYDescFallback(t *testing.T) {
	tax := taxCon("DOM.SUB.CON")
	ks := []Key{{ID: "DOM.SUB.CON.AAAA", Origin: Origin{File: "a.go", Line: 1}}}
	p := valProject(ks...)

	m, diags := Project(p, tax)
	if len(diags) != 0 {
		t.Fatalf("diagnósticos = %v", diags)
	}
	ruta := "dicc/DOM/SUB/CON.md"
	want := "# DOM.SUB.CON\n\n" +
		"<!-- autogenerado por dicc; no editar a mano -->\n\n" +
		"## DOM.SUB.CON.AAAA\n\n" +
		"- **Origen:** a.go\n" +
		"\n---\n"
	if m[ruta] != want {
		t.Fatalf("contenido = %q, quería %q", m[ruta], want)
	}
}

func TestProjectVacio(t *testing.T) {
	ks := []Key{{ID: "A.B.C.X", Origin: Origin{File: "a.go", Line: 1}}}
	p := valProject(ks...)

	for _, tax := range []*Taxonomy{
		{Missing: true, Dominios: map[string]Dominio{}},
		{Dominios: map[string]Dominio{}},
		nil,
	} {
		m, diags := Project(p, tax)
		if m == nil || len(m) != 0 || len(diags) != 0 {
			t.Fatalf("Project vacío = %+v / %v", m, diags)
		}
	}
}

func TestProjectOmiteFueraDeTaxonomia(t *testing.T) {
	tax := taxCon("A.B.C")
	ks := []Key{{ID: "X.Y.Z.W", Origin: Origin{File: "a.go", Line: 1}}}
	p := valProject(ks...)
	m, diags := Project(p, tax)
	if len(m) != 0 || len(diags) != 0 {
		t.Fatalf("Project = %+v / %v, quería vacío sin diagnósticos", m, diags)
	}
}

func TestProjectParticion(t *testing.T) {
	tax := taxCon("DOM.SUB.CON")
	var ks []Key
	for i := 0; i < 51; i++ {
		ks = append(ks, Key{
			ID:     fmt.Sprintf("DOM.SUB.CON.S%02d.K%03d", i%3, i),
			Desc:   "ficha",
			Origin: Origin{File: "a.go", Line: i + 1},
		})
	}
	p := valProject(ks...)
	m, diags := Project(p, tax)
	if len(diags) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", diags)
	}
	if len(m) != 3 {
		t.Fatalf("archivos = %v, quería tres", m)
	}
	if _, ok := m["dicc/DOM/SUB/CON.md"]; ok {
		t.Error("se generó el archivo único pese a partir")
	}
	for s := 0; s < 3; s++ {
		ruta := fmt.Sprintf("dicc/DOM/SUB/CON/S%02d.md", s)
		contenido, ok := m[ruta]
		if !ok {
			t.Fatalf("falta %s", ruta)
		}
		if !strings.Contains(contenido, "# DOM.SUB.CON  — S") {
			t.Errorf("%s: título sin sufijo", ruta)
		}
		if got := strings.Count(contenido, "## DOM.SUB.CON."); got != 17 {
			t.Errorf("%s: fichas = %d, quería 17", ruta, got)
		}
	}
}

func TestProjectUmbralFichas(t *testing.T) {
	construir := func(n int) (*ProjectModel, *Taxonomy) {
		tax := taxCon("DOM.SUB.CON")
		modConcept(tax, "DOM", "SUB", "CON", func(c *Concepto) { c.MaxFichas = 2 })
		var ks []Key
		for i := 0; i < n; i++ {
			ks = append(ks, Key{ID: fmt.Sprintf("DOM.SUB.CON.G%d.K%d", i, i), Desc: "x", Origin: Origin{File: "a.go", Line: i + 1}})
		}
		return valProject(ks...), tax
	}

	p2, tax2 := construir(2)
	m2, d2 := Project(p2, tax2)
	if len(d2) != 0 || len(m2) != 1 {
		t.Fatalf("2 claves: %+v / %v, quería un archivo", m2, d2)
	}
	p3, tax3 := construir(3)
	m3, d3 := Project(p3, tax3)
	if len(d3) != 0 || len(m3) != 3 {
		t.Fatalf("3 claves: %+v / %v, quería tres archivos", m3, d3)
	}
}

func TestProjectUmbralLineas(t *testing.T) {
	tax := taxCon("DOM.SUB.CON")
	modConcept(tax, "DOM", "SUB", "CON", func(c *Concepto) { c.MaxLineas = 1 })
	ks := []Key{
		{ID: "DOM.SUB.CON.G0.K0", Desc: "x", Origin: Origin{File: "a.go", Line: 1}},
		{ID: "DOM.SUB.CON.G1.K1", Desc: "y", Origin: Origin{File: "a.go", Line: 2}},
	}
	m, diags := Project(valProject(ks...), tax)
	if len(diags) != 0 || len(m) != 2 {
		t.Fatalf("partición por líneas: %+v / %v, quería dos archivos", m, diags)
	}

	tax2 := taxCon("DOM.SUB.CON")
	modConcept(tax2, "DOM", "SUB", "CON", func(c *Concepto) { c.MaxLineas = 100000 })
	m2, d2 := Project(valProject(ks...), tax2)
	if len(d2) != 0 || len(m2) != 1 {
		t.Fatalf("sin exceder líneas: %+v / %v, quería un archivo", m2, d2)
	}
}

func TestProjectD111(t *testing.T) {
	tax := taxCon("DOM.SUB.CON")
	var ks []Key
	ks = append(ks, Key{ID: "DOM.SUB.CON.FOUR", Desc: "cuatro", Origin: Origin{File: "a.go", Line: 1}})
	for i := 0; i < 50; i++ {
		ks = append(ks, Key{ID: fmt.Sprintf("DOM.SUB.CON.G%02d.K%d", i, i), Desc: "x", Origin: Origin{File: "a.go", Line: i + 2}})
	}
	m, diags := Project(valProject(ks...), tax)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D111"}) {
		t.Fatalf("diagnósticos = %v, quería [D111]", got)
	}
	d := diags[0]
	if d.Severity != Warning || d.File != taxonomyFile || d.Line != 0 ||
		d.Message != `concepto "DOM.SUB.CON" supera umbral y no tiene segmento para partir` {
		t.Errorf("D111 = %+v", d)
	}
	if len(m) != 1 {
		t.Errorf("archivos = %v, quería uno", m)
	}
}

func TestProjectD016CaseInsensitive(t *testing.T) {
	tax := taxCon("DOM.SUB.ONE", "DOM.SUB.TWO")
	modConcept(tax, "DOM", "SUB", "ONE", func(c *Concepto) { c.Archivo = "X" })
	modConcept(tax, "DOM", "SUB", "TWO", func(c *Concepto) { c.Archivo = "x" })
	ks := []Key{
		{ID: "DOM.SUB.ONE.A", Origin: Origin{File: "a.go", Line: 1}},
		{ID: "DOM.SUB.TWO.B", Origin: Origin{File: "b.go", Line: 2}},
	}
	m, diags := Project(valProject(ks...), tax)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D016"}) {
		t.Fatalf("diagnósticos = %v, quería [D016]", got)
	}
	d := diags[0]
	if d.Severity != Error || d.File != "dicc/DOM/SUB/x.md" ||
		d.Message != `ruta "dicc/DOM/SUB/x.md" colisiona con "dicc/DOM/SUB/X.md"` {
		t.Errorf("D016 = %+v", d)
	}
	if len(m) != 2 {
		t.Errorf("archivos = %v, quería dos entradas con distinto caso", m)
	}
}

func TestProjectD016Cluster(t *testing.T) {
	tax := taxCon("DOM.SUB.ONE", "DOM.SUB.THREE", "DOM.SUB.TWO")
	modConcept(tax, "DOM", "SUB", "ONE", func(c *Concepto) { c.Archivo = "X" })
	modConcept(tax, "DOM", "SUB", "THREE", func(c *Concepto) { c.Archivo = "X" })
	modConcept(tax, "DOM", "SUB", "TWO", func(c *Concepto) { c.Archivo = "x" })
	ks := []Key{
		{ID: "DOM.SUB.ONE.A", Origin: Origin{File: "a.go", Line: 1}},
		{ID: "DOM.SUB.THREE.B", Origin: Origin{File: "b.go", Line: 2}},
		{ID: "DOM.SUB.TWO.C", Origin: Origin{File: "c.go", Line: 3}},
	}
	m, diags := Project(valProject(ks...), tax)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D016", "D016"}) {
		t.Fatalf("diagnósticos = %v, quería dos D016", got)
	}
	if len(m) != 2 {
		t.Errorf("archivos = %v, quería X.md y x.md", m)
	}
	if diags[0].File != "dicc/DOM/SUB/X.md" || diags[1].File != "dicc/DOM/SUB/x.md" {
		t.Errorf("ubicaciones D016 = %+v", diags)
	}
	if diags[0].Message != `ruta "dicc/DOM/SUB/X.md" colisiona con "dicc/DOM/SUB/X.md"` {
		t.Errorf("primer D016 = %q", diags[0].Message)
	}
	if diags[1].Message != `ruta "dicc/DOM/SUB/x.md" colisiona con "dicc/DOM/SUB/X.md"` {
		t.Errorf("segundo D016 = %q", diags[1].Message)
	}
}

func TestProjectD016PrimeraGenerada(t *testing.T) {
	tax := taxCon("DOM.SUB.AAA", "DOM.SUB.BBB")
	modConcept(tax, "DOM", "SUB", "AAA", func(c *Concepto) { c.Archivo = "x" })
	modConcept(tax, "DOM", "SUB", "BBB", func(c *Concepto) { c.Archivo = "X" })
	ks := []Key{
		{ID: "DOM.SUB.AAA.A", Desc: "contenido AAA", Origin: Origin{File: "a.go", Line: 1}},
		{ID: "DOM.SUB.BBB.B", Desc: "contenido BBB", Origin: Origin{File: "b.go", Line: 2}},
	}
	m, diags := Project(valProject(ks...), tax)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D016"}) {
		t.Fatalf("diagnósticos = %v, quería [D016]", got)
	}
	d := diags[0]
	if d.File != "dicc/DOM/SUB/X.md" ||
		d.Message != `ruta "dicc/DOM/SUB/X.md" colisiona con "dicc/DOM/SUB/x.md"` {
		t.Errorf("D016 = %+v", d)
	}
	x := m["dicc/DOM/SUB/x.md"]
	if !strings.Contains(x, "contenido AAA") || strings.Contains(x, "contenido BBB") {
		t.Errorf("contenido de x.md no es el de la primera generación: %q", x)
	}
	X := m["dicc/DOM/SUB/X.md"]
	if !strings.Contains(X, "contenido BBB") {
		t.Errorf("contenido de X.md = %q", X)
	}
}

func TestProjectD112(t *testing.T) {
	largo := strings.Repeat("a", 64)
	tax := taxCon(largo + "." + largo + "." + largo)
	modConcept(tax, largo, largo, largo, func(c *Concepto) { c.Archivo = largo })
	ks := []Key{{ID: largo + "." + largo + "." + largo + ".A", Origin: Origin{File: "a.go", Line: 1}}}
	m, diags := Project(valProject(ks...), tax)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D112"}) {
		t.Fatalf("diagnósticos = %v, quería [D112]", got)
	}
	d := diags[0]
	if d.Severity != Warning || d.File != "dicc/"+largo+"/"+largo+"/"+largo+".md" {
		t.Errorf("D112 = %+v", d)
	}
	if !strings.HasPrefix(d.Message, `ruta "`) || !strings.Contains(d.Message, "excede 200 caracteres") {
		t.Errorf("mensaje = %q", d.Message)
	}
	if len(m) != 1 {
		t.Errorf("archivos = %v, quería uno", m)
	}
}

func TestProjectDeterminismo(t *testing.T) {
	tax := taxCon("DOM.SUB.CON")
	ks := []Key{
		{ID: "DOM.SUB.CON.A", Desc: "a", Origin: Origin{File: "a.go", Line: 1}},
		{ID: "DOM.SUB.CON.B", Desc: "b", Origin: Origin{File: "b.go", Line: 2}},
	}
	p := valProject(ks...)
	p.Vars = []Var{{KeyID: "DOM.SUB.CON.A", Name: "v", Origin: Origin{File: "a.go", Line: 3}}}

	m1, d1 := Project(p, tax)
	m2, d2 := Project(p, tax)
	if !reflect.DeepEqual(m1, m2) {
		t.Fatalf("mapas difieren:\n%+v\n%+v", m1, m2)
	}
	if !reflect.DeepEqual(diagProjection(d1), diagProjection(d2)) {
		t.Fatalf("diagnósticos difieren:\n%+v\n%+v", d1, d2)
	}
}

func TestFindOrphans(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "dicc", "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	escribir := func(rel, body string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	escribir("dicc/generado.md", "gen")
	escribir("dicc/huerfano.md", generatedMarker+"\nh")
	escribir("dicc/sub/huerfano2.md", generatedMarker+"\nh2")
	escribir("dicc/manual.md", "documento escrito a mano")
	escribir("dicc/manual-grande.md", strings.Repeat("x", 70<<10))
	escribir("dicc/notas.txt", "n")

	generated := map[string]string{"dicc/generado.md": "gen"}
	diags := FindOrphans(root, generated)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D103", "D103"}) {
		t.Fatalf("diagnósticos = %v, quería dos D103", got)
	}
	want := []string{"dicc/huerfano.md", "dicc/sub/huerfano2.md"}
	for i, w := range want {
		d := diags[i]
		if d.Severity != Warning || d.File != w || d.Line != 0 ||
			d.Message != fmt.Sprintf("archivo huérfano %q en dicc/", w) {
			t.Errorf("D103[%d] = %+v", i, d)
		}
	}
}

func TestFindOrphansSinDicc(t *testing.T) {
	if diags := FindOrphans(t.TempDir(), map[string]string{}); len(diags) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", diags)
	}
}
