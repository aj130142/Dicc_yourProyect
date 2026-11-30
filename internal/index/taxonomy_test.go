package index

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const skeletonToml = `# dicc.toml — vocabulario válido del proyecto.
# Toda key //dicc:key debe pertenecer a un concepto declarado aquí.
#
# Estructura de tres niveles: dominio → subdominio → concepto.
#
# Ejemplo:
#
#   [CLI]
#   desc = "Interfaz de línea de comandos"
#
#   [CLI.menu]
#   desc = "Pantallas de menú"
#
#   [CLI.menu.hubBattle]
#   desc = "Menú principal de batalla"
#
# Opcionales por concepto:
#   archivo    = "nombre-sin-extension"
#   max_fichas = 50
#   max_lineas = 800
`

func loadToml(t *testing.T, contenido string) (*Taxonomy, []Diagnostic) {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, taxonomyFile), []byte(contenido), 0o644); err != nil {
		t.Fatal(err)
	}
	tax, diags, err := LoadTaxonomy(dir)
	if err != nil {
		t.Fatalf("LoadTaxonomy: %v", err)
	}
	return tax, diags
}

func TestTaxonomyTresNiveles(t *testing.T) {
	contenido := `
[DOM]
desc = "Dominio"

[DOM.sub]
desc = "Subdominio"

[DOM.sub.concepto]
desc = "Concepto"
archivo = "custom"
max_fichas = 30
max_lineas = 500
`
	tax, diags := loadToml(t, contenido)
	if len(diags) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", diags)
	}
	if tax.Missing || tax.Empty() {
		t.Fatalf("Missing=%v Empty=%v, quería false/false", tax.Missing, tax.Empty())
	}
	d, ok := tax.Dominios["DOM"]
	if !ok || d.Desc != "Dominio" {
		t.Fatalf("dominio = %+v", d)
	}
	s, ok := d.Subdominios["sub"]
	if !ok || s.Desc != "Subdominio" {
		t.Fatalf("subdominio = %+v", s)
	}
	c, ok := s.Conceptos["concepto"]
	if !ok {
		t.Fatalf("falta concepto con: %+v", s.Conceptos)
	}
	if c.Desc != "Concepto" || c.Archivo != "custom" || c.MaxFichas != 30 || c.MaxLineas != 500 {
		t.Errorf("concepto = %+v", c)
	}

	okC, detalle := tax.Contains("DOM.sub.concepto.cualquier")
	if !okC || detalle != "" {
		t.Errorf("Contains ok=%v detalle=%q", okC, detalle)
	}
	okC, detalle = tax.Contains("OTRO.sub.concepto.cualquier")
	if okC || detalle != `dominio "OTRO"` {
		t.Errorf("Contains dominio = %v %q", okC, detalle)
	}
	okC, detalle = tax.Contains("DOM.otro.con.cualquier")
	if okC || detalle != `subdominio "otro"` {
		t.Errorf("Contains subdominio = %v %q", okC, detalle)
	}
	okC, detalle = tax.Contains("DOM.sub.otro.cualquier")
	if okC || detalle != `concepto "otro"` {
		t.Errorf("Contains concepto = %v %q", okC, detalle)
	}
}

func TestTaxonomyMissing(t *testing.T) {
	dir := t.TempDir()
	tax, diags, err := LoadTaxonomy(dir)
	if err != nil {
		t.Fatalf("LoadTaxonomy: %v", err)
	}
	if !tax.Missing || !tax.Empty() {
		t.Fatalf("Missing=%v Empty=%v, quería true/true", tax.Missing, tax.Empty())
	}
	if len(diags) != 1 {
		t.Fatalf("diagnósticos = %v, quería uno", diags)
	}
	d := diags[0]
	if d.Code != "D011" || d.Severity != Error || d.File != taxonomyFile || d.Line != 0 ||
		d.Message != "dicc.toml no encontrado" {
		t.Fatalf("D011-A = %+v", d)
	}
}

func TestTaxonomyEsqueleto(t *testing.T) {
	tax, diags := loadToml(t, skeletonToml)
	if len(diags) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", diags)
	}
	if tax.Missing || !tax.Empty() {
		t.Fatalf("Missing=%v Empty=%v, quería false/true", tax.Missing, tax.Empty())
	}
}

func TestTaxonomyCuatroNiveles(t *testing.T) {
	contenido := `
[A]
desc = "a"
[A.B]
desc = "b"
[A.B.C]
desc = "c"
[A.B.C.D]
desc = "d"
`
	tax, diags := loadToml(t, contenido)
	if len(diags) != 1 || diags[0].Code != "D012" {
		t.Fatalf("diagnósticos = %v, quería un D012", diags)
	}
	if !strings.Contains(diags[0].Message, "cuarto nivel") {
		t.Errorf("mensaje = %q", diags[0].Message)
	}
	if _, ok := tax.Dominios["A"].Subdominios["B"].Conceptos["C"]; !ok {
		t.Errorf("concepto C omitido: %+v", tax.Dominios)
	}
}

func TestTaxonomyD012Tabla(t *testing.T) {
	casos := []struct {
		name     string
		toml     string
		contiene string
	}{
		{"raiz-escalar", `foo = 1`, "valor no tabla en la raíz"},
		{"unknown-dominio", "[A]\ndesc=\"a\"\nfoo=1", "campo desconocido"},
		{"unknown-subdominio", "[A]\n[A.B]\ndesc=\"b\"\nfoo=1", "campo desconocido"},
		{"unknown-concepto", "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\nfoo=1", "campo desconocido"},
		{"desc-dominio-tipo", "[A]\ndesc=1", `"desc" debe ser string en dominio "A"`},
		{"desc-subdominio-tipo", "[A]\n[A.B]\ndesc=1", `"desc" debe ser string en subdominio "A.B"`},
		{"desc-concepto-tipo", "[A]\n[A.B]\n[A.B.C]\ndesc=1", `"desc" debe ser string en concepto "A.B.C"`},
		{"archivo-no-string", "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\narchivo=1", `"archivo" debe ser string`},
		{"archivo-invalido", "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\narchivo=\"x.y\"", "archivo inválido"},
		{"max-fichas-cero", "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\nmax_fichas=0", `"max_fichas" debe ser entero positivo`},
		{"max-fichas-negativo", "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\nmax_fichas=-1", `"max_fichas" debe ser entero positivo`},
		{"max-fichas-string", "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\nmax_fichas=\"3\"", `"max_fichas" debe ser entero positivo`},
		{"max-fichas-float", "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\nmax_fichas=1.5", `"max_fichas" debe ser entero positivo`},
		{"max-lineas-cero", "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\nmax_lineas=0", `"max_lineas" debe ser entero positivo`},
		{"cuarto-nivel", "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\n[A.B.C.D]\ndesc=\"d\"", "cuarto nivel"},
		{"nombre-dominio-invalido", "[1A]\ndesc=\"a\"", "nombre de tabla inválido"},
		{"nombre-subdominio-invalido", "[A]\n[A.1B]\ndesc=\"b\"", "nombre de tabla inválido"},
		{"nombre-concepto-reservado", "[A]\n[A.B]\n[A.B.CON]\ndesc=\"c\"", "nombre de tabla inválido"},
		{"tabla-campo-archivo-concepto", "[A]\n[A.B.archivo]\ndesc=\"c\"", "nombre de tabla inválido"},
		{"tabla-campo-archivo-subdominio", "[A.archivo]\ndesc=\"a\"", "nombre de tabla inválido"},
		{"tabla-campo-max-fichas", "[A]\n[A.B.max_fichas]\ndesc=\"c\"", "nombre de tabla inválido"},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			tax, diags := loadToml(t, c.toml)
			if tax == nil {
				t.Fatal("taxonomía nula")
			}
			if len(diags) != 1 || diags[0].Code != "D012" {
				t.Fatalf("diagnósticos = %v, quería exactamente un D012", diags)
			}
			d := diags[0]
			if d.Severity != Error || d.File != taxonomyFile || d.Line != 0 {
				t.Errorf("diagnóstico = %+v", d)
			}
			if !strings.Contains(d.Message, c.contiene) {
				t.Errorf("mensaje = %q, quería que contuviera %q", d.Message, c.contiene)
			}
		})
	}
}

func TestTaxonomyD012MultiplesDeterministas(t *testing.T) {
	contenido := "[A]\nfoo=1\n[B]\nbar=2\n"
	_, primero := loadToml(t, contenido)
	_, segundo := loadToml(t, contenido)
	if !reflect.DeepEqual(primero, segundo) {
		t.Fatalf("dos corridas difieren:\n%v\n%v", primero, segundo)
	}
	if len(primero) != 2 {
		t.Fatalf("diagnósticos = %v, quería dos D012", primero)
	}
	for _, d := range primero {
		if d.Code != "D012" || d.File != taxonomyFile {
			t.Errorf("diagnóstico = %+v", d)
		}
	}
}

func TestTaxonomySintaxisInvalida(t *testing.T) {
	tax, diags := loadToml(t, "[A")
	if tax == nil {
		t.Fatal("taxonomía nula")
	}
	if len(diags) != 1 || diags[0].Code != "D012" {
		t.Fatalf("diagnósticos = %v, quería un D012", diags)
	}

	tax2, diags2 := loadToml(t, "[[A]]\ndesc=\"a\"")
	if tax2 == nil {
		t.Fatal("taxonomía nula")
	}
	if len(diags2) != 1 || diags2[0].Code != "D012" {
		t.Fatalf("array de tablas: diagnósticos = %v, quería un D012", diags2)
	}
}

func TestTaxonomyD108(t *testing.T) {
	sinDesc := "[A]\n[A.B]\n[A.B.C]\nmax_fichas=10"
	tax, diags := loadToml(t, sinDesc)
	if len(diags) != 1 || diags[0].Code != "D108" {
		t.Fatalf("sin desc: diagnósticos = %v, quería un D108", diags)
	}
	if diags[0].Severity != Warning || diags[0].File != taxonomyFile {
		t.Errorf("D108 = %+v", diags[0])
	}
	if diags[0].Message != `concepto "A.B.C" sin desc en dicc.toml` {
		t.Errorf("mensaje = %q", diags[0].Message)
	}
	if _, ok := tax.Dominios["A"].Subdominios["B"].Conceptos["C"]; !ok {
		t.Error("concepto omitido pese al D108")
	}

	vacia := "[A.B.C]\ndesc=\"\""
	_, diags = loadToml(t, vacia)
	if len(diags) != 1 || diags[0].Code != "D108" {
		t.Fatalf("desc vacía: diagnósticos = %v, quería un D108", diags)
	}
}

func TestTaxonomyD109(t *testing.T) {
	contenido := "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\narchivo=\"C\"\n"
	tax, diags := loadToml(t, contenido)
	if len(diags) != 1 || diags[0].Code != "D109" {
		t.Fatalf("diagnósticos = %v, quería un D109", diags)
	}
	d := diags[0]
	if d.Severity != Warning || d.File != taxonomyFile {
		t.Errorf("D109 = %+v", d)
	}
	if d.Message != `archivo "C" redundante en concepto "A.B.C"` {
		t.Errorf("mensaje = %q", d.Message)
	}
	c := tax.Dominios["A"].Subdominios["B"].Conceptos["C"]
	if c.Archivo != "C" {
		t.Errorf("Archivo = %q, quería C", c.Archivo)
	}

	control := "[A.B.C]\ndesc=\"c\"\narchivo=\"otro\"\n"
	if _, diags := loadToml(t, control); len(diags) != 0 {
		t.Fatalf("control: diagnósticos = %v, quería ninguno", diags)
	}
}

func TestTaxonomyEmpty(t *testing.T) {
	if tax, diags := loadToml(t, ""); len(diags) != 0 || !tax.Empty() || tax.Missing {
		t.Fatalf("vacío: %+v %v", tax, diags)
	}
	soloDominios := "[A]\ndesc=\"a\"\n[A.B]\ndesc=\"b\"\n"
	if tax, diags := loadToml(t, soloDominios); len(diags) != 0 || !tax.Empty() {
		t.Fatalf("solo dominios: %+v %v", tax, diags)
	}
	conConcepto := soloDominios + "[A.B.C]\ndesc=\"c\"\n"
	if tax, diags := loadToml(t, conConcepto); len(diags) != 0 || tax.Empty() {
		t.Fatalf("con concepto: %+v %v", tax, diags)
	}
}

func TestTaxonomySegmentoLimite(t *testing.T) {
	ok64 := strings.Repeat("a", 64)
	mal65 := strings.Repeat("a", 65)

	casos := []struct {
		name  string
		toml  string
		vacio bool
	}{
		{"dominio-65", "[" + mal65 + "]\ndesc=\"a\"\n", true},
		{"subdominio-65", "[A]\ndesc=\"a\"\n[A." + mal65 + "]\ndesc=\"b\"\n", true},
		{"concepto-65", "[A]\ndesc=\"a\"\n[A.B]\ndesc=\"b\"\n[A.B." + mal65 + "]\ndesc=\"c\"\n", true},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			tax, diags := loadToml(t, c.toml)
			if len(diags) != 1 || diags[0].Code != "D012" {
				t.Fatalf("diagnósticos = %v, quería un D012", diags)
			}
			if !strings.Contains(diags[0].Message, "nombre de tabla inválido") {
				t.Errorf("mensaje = %q", diags[0].Message)
			}
			if tax.Empty() != c.vacio {
				t.Errorf("Empty = %v, quería %v", tax.Empty(), c.vacio)
			}
		})
	}

	controlDom := "[" + ok64 + "]\ndesc=\"a\"\n"
	if tax, diags := loadToml(t, controlDom); len(diags) != 0 || len(tax.Dominios) != 1 {
		t.Fatalf("dominio de 64: %+v %v", tax, diags)
	}

	archivo65 := "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\narchivo=\"" + mal65 + "\"\n"
	tax, diags := loadToml(t, archivo65)
	if len(diags) != 1 || diags[0].Code != "D012" || !strings.Contains(diags[0].Message, "archivo inválido") {
		t.Fatalf("archivo 65: diagnósticos = %v", diags)
	}
	c := tax.Dominios["A"].Subdominios["B"].Conceptos["C"]
	if c.Archivo != "" {
		t.Errorf("Archivo = %q, quería vacío", c.Archivo)
	}

	archivo64 := "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\narchivo=\"" + ok64 + "\"\n"
	tax, diags = loadToml(t, archivo64)
	if len(diags) != 0 {
		t.Fatalf("archivo 64: diagnósticos = %v, quería ninguno", diags)
	}
	if got := tax.Dominios["A"].Subdominios["B"].Conceptos["C"].Archivo; got != ok64 {
		t.Errorf("Archivo = %q, quería el de 64", got)
	}
}
