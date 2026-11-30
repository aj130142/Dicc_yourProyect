package index

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func parseSnippet(t *testing.T, src string) *FileModel {
	t.Helper()
	return parseAt(t, "a.go", src)
}

func parseAt(t *testing.T, rel, src string) *FileModel {
	t.Helper()
	dir := t.TempDir()
	abs := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(abs, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	fm, err := ParseFile(abs, rel)
	if err != nil {
		t.Fatal(err)
	}
	return fm
}

func codes(ds []Diagnostic) []string {
	if len(ds) == 0 {
		return nil
	}
	out := make([]string, 0, len(ds))
	for _, d := range ds {
		out = append(out, d.Code)
	}
	return out
}

const happySrc = `package main

//dicc:key DOM.SUB.CORE.UNO
//dicc:desc Descripción suficientemente larga
//dicc:estado hecho
//dicc:fase beta
//dicc:nota una nota
//dicc:nota otra nota
//dicc:deps A.B.C.D, X.Y.Z.W
//dicc:asset static/logo.png
func Uno() {}

type T struct{}

//dicc:key DOM.SUB.CORE.MET
//dicc:desc Método con receptor puntero
func (t *T) Met() {}

//dicc:key DOM.SUB.CORE.K1
//dicc:desc Constante individual
const K1 = 1

const (
	//dicc:key DOM.SUB.CORE.K2
	//dicc:desc Constante agrupada
	K2 = 2
)

type S struct {
	//dicc:key DOM.SUB.CORE.CAMPO
	//dicc:desc Campo de struct
	Campo int
}

type I interface {
	//dicc:key DOM.SUB.CORE.IMET
	//dicc:desc Método de interface
	IMet(x int) error
}

//dicc:key DOM.SUB.CORE.FUNVAR
//dicc:desc Función contenedora
func FunVar() {
	//dicc:var nombre Desc de variable implícita
	var nombre int
	_ = nombre
}

//dicc:var DOM.SUB.CORE.FUNVAR otro Desc con key explícita
var otro int

//go:embed static/logo.png
var _ = 0
`

func TestParserAsociacionCompleta(t *testing.T) {
	fm := parseSnippet(t, happySrc)

	if len(fm.Diagnostics) != 0 {
		t.Fatalf("diagnósticos inesperados: %v", fm.Diagnostics)
	}
	if fm.Directives != 22 {
		t.Errorf("Directives = %d, quería 22", fm.Directives)
	}
	if len(fm.Keys) != 7 {
		t.Fatalf("keys = %d, quería 7: %+v", len(fm.Keys), fm.Keys)
	}
	if fm.Hash == "" || fm.Size == 0 || fm.MTime == 0 {
		t.Errorf("metadatos incompletos: hash=%q size=%d mtime=%d", fm.Hash, fm.Size, fm.MTime)
	}

	porID := make(map[string]Key)
	for _, k := range fm.Keys {
		porID[k.ID] = k
	}

	uno := porID["DOM.SUB.CORE.UNO"]
	if uno.Origin.File != "a.go" || uno.Origin.Symbol != "Uno" || uno.Origin.Line == 0 {
		t.Errorf("origen UNO = %+v", uno.Origin)
	}
	if uno.Desc != "Descripción suficientemente larga" || uno.Estado != "hecho" || uno.Fase != "beta" {
		t.Errorf("campos UNO = %+v", uno)
	}
	if !reflect.DeepEqual(uno.Notas, []string{"una nota", "otra nota"}) {
		t.Errorf("notas UNO = %v", uno.Notas)
	}
	if !reflect.DeepEqual(uno.Deps, []string{"A.B.C.D", "X.Y.Z.W"}) {
		t.Errorf("deps UNO = %v", uno.Deps)
	}
	if !reflect.DeepEqual(uno.Assets, []string{"static/logo.png"}) {
		t.Errorf("assets UNO = %v", uno.Assets)
	}

	symbols := map[string]string{
		"DOM.SUB.CORE.MET":    "T.Met",
		"DOM.SUB.CORE.K1":     "K1",
		"DOM.SUB.CORE.K2":     "K2",
		"DOM.SUB.CORE.CAMPO":  "S.Campo",
		"DOM.SUB.CORE.IMET":   "IMet",
		"DOM.SUB.CORE.FUNVAR": "FunVar",
	}
	for id, sym := range symbols {
		k, ok := porID[id]
		if !ok {
			t.Fatalf("falta key %s", id)
		}
		if k.Origin.Symbol != sym || k.Origin.Line == 0 {
			t.Errorf("%s: origen = %+v, quería símbolo %s", id, k.Origin, sym)
		}
	}

	if len(fm.Vars) != 2 {
		t.Fatalf("vars = %d, quería 2", len(fm.Vars))
	}
	vars := make(map[string]Var)
	for _, v := range fm.Vars {
		vars[v.Name] = v
	}
	impl := vars["nombre"]
	if impl.KeyID != "DOM.SUB.CORE.FUNVAR" || impl.Desc != "Desc de variable implícita" {
		t.Errorf("var implícita = %+v", impl)
	}
	if impl.Origin.Symbol != "nombre" || impl.Origin.Line == 0 {
		t.Errorf("origen var implícita = %+v", impl.Origin)
	}
	exp := vars["otro"]
	if exp.KeyID != "DOM.SUB.CORE.FUNVAR" || exp.Desc != "Desc con key explícita" {
		t.Errorf("var explícita = %+v", exp)
	}
	if exp.Origin.Symbol != "otro" || exp.Origin.Line == 0 {
		t.Errorf("origen var explícita = %+v", exp.Origin)
	}

	if len(fm.Assets) != 1 {
		t.Fatalf("assets = %d, quería 1", len(fm.Assets))
	}
	a := fm.Assets[0]
	if a.Path != "static/logo.png" || a.KeyID != "DOM.SUB.CORE.UNO" || !a.Embedded {
		t.Errorf("asset = %+v", a)
	}
	if a.Origin.Symbol != "Uno" || a.Origin.Line == 0 {
		t.Errorf("origen asset = %+v", a.Origin)
	}
}

func TestParserDiagnosticoUnico(t *testing.T) {
	larga := "//dicc:desc Descripcion larga\n"
	casos := []struct {
		name string
		src  string
		want []string
	}{
		{"D001-segmento-vacio", "package main\n\n//dicc:key DOM.SUB..CON\n" + larga + "func F(){}\n", []string{"D001"}},
		{"D001-segmento-invalido", "package main\n\n//dicc:key DOM.SUB.CORE.1BAD\n" + larga + "func F(){}\n", []string{"D001"}},
		{"D001-reservado", "package main\n\n//dicc:key DOM.SUB.CORE.CON\n" + larga + "func F(){}\n", []string{"D001"}},
		{"D002", "package main\n\n//dicc:key DOM.SUB.CORE\n" + larga + "func F(){}\n", []string{"D002"}},
		{"D003", "package main\n\n//dicc:key DOM." + strings.Repeat("a", 65) + ".SUB.CORE\n" + larga + "func F(){}\n", []string{"D003"}},
		{"D003-antes-de-D002", "package main\n\n//dicc:key A." + strings.Repeat("b", 65) + "\n" + larga + "func F(){}\n", []string{"D003"}},
		{"D004", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n" + larga + "//dicc:cosa hola\nfunc F(){}\n", []string{"D004"}},
		{"D005-estado", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n//dicc:estado\n" + larga + "func F(){}\n", []string{"D005"}},
		{"D005-asset", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n" + larga + "//dicc:asset\nfunc F(){}\n", []string{"D005"}},
		{"D006-key", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n" + larga, []string{"D006"}},
		{"D006-var", "package main\n\n//dicc:var DOM.SUB.CORE.UNO nombre Desc\n", []string{"D006"}},
		{"D008", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\nfunc F(){}\n", []string{"D008"}},
		{"D014-desc", "package main\n\n" + larga + "func F(){}\n", []string{"D014"}},
		{"D014-var", "package main\n\n//dicc:var nombre Desc de variable\nfunc F(){}\n", []string{"D014"}},
		{"D015-desc", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n//dicc:desc primera descripcion\n//dicc:desc segunda descripcion\nfunc F(){}\n", []string{"D015"}},
		{"D015-key", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n//dicc:key DOM.SUB.CORE.DOS\n" + larga + "func F(){}\n", []string{"D015"}},
		{"D015-estado", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n" + larga + "//dicc:estado hecho\n//dicc:estado pendiente\nfunc F(){}\n", []string{"D015"}},
		{"D101", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n//dicc:desc\nfunc F(){}\n", []string{"D101"}},
		{"D102", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n//dicc:desc corta\nfunc F(){}\n", []string{"D102"}},
		{"D105", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n" + larga + "//dicc:asset missing.bin\nfunc F(){}\n", []string{"D105"}},
		{"D107", "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n" + larga + "//dicc:estado finished\nfunc F(){}\n", []string{"D107"}},
	}

	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			fm := parseSnippet(t, c.src)
			if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("diagnósticos = %v, quería %v", got, c.want)
			}
		})
	}
}

func TestParserSintaxisInvalida(t *testing.T) {
	fm := parseSnippet(t, "package main\n\nfunc {\n")
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D018"}) {
		t.Fatalf("diagnósticos = %v, quería [D018]", got)
	}
	if fm.Directives != 0 || len(fm.Keys) != 0 || len(fm.Vars) != 0 || len(fm.Assets) != 0 {
		t.Errorf("archivo inválido aportó datos: directives=%d keys=%d vars=%d assets=%d",
			fm.Directives, len(fm.Keys), len(fm.Vars), len(fm.Assets))
	}
}

func TestParserVarInvalida(t *testing.T) {
	fm := parseSnippet(t, "package main\n\n//dicc:var DOM.SUB.CORE.1MAL nombre Desc\nfunc F(){}\n")
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D001"}) {
		t.Fatalf("diagnósticos = %v, quería [D001]", got)
	}
	if len(fm.Vars) != 0 {
		t.Errorf("vars = %d, quería 0", len(fm.Vars))
	}
}

func TestParserVarSinNombre(t *testing.T) {
	fm := parseSnippet(t, "package main\n\n//dicc:var DOM.SUB.CORE.UNO\nfunc F(){}\n")
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D005"}) {
		t.Fatalf("diagnósticos = %v, quería [D005]", got)
	}
}

func assetSrc(embed, asset string) string {
	var b strings.Builder
	b.WriteString("package main\n\n")
	if embed != "" {
		b.WriteString("//go:embed " + embed + "\nvar _ = 0\n\n")
	}
	b.WriteString("//dicc:key DOM.SUB.CORE.UNO\n")
	b.WriteString("//dicc:desc Descripcion larga\n")
	b.WriteString("//dicc:asset " + asset + "\n")
	b.WriteString("func F(){}\n")
	return b.String()
}

func TestParserAssets(t *testing.T) {
	casos := []struct {
		name     string
		embed    string
		asset    string
		embedded bool
		want     []string
	}{
		{"exacto", "static/logo.png", "static/logo.png", true, nil},
		{"glob", "static/*.png", "static/logo.png", true, nil},
		{"directorio", "static", "static/img/logo.png", true, nil},
		{"all", "all:static", "static/x.bin", true, nil},
		{"sin-embed", "", "missing.bin", false, []string{"D105"}},
		{"absoluta", "", "/tmp/x.png", false, []string{"D105"}},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			fm := parseSnippet(t, assetSrc(c.embed, c.asset))
			if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("diagnósticos = %v, quería %v", got, c.want)
			}
			if len(fm.Assets) != 1 {
				t.Fatalf("assets = %d, quería 1", len(fm.Assets))
			}
			a := fm.Assets[0]
			if a.Path != c.asset {
				t.Errorf("ruta = %q, quería %q", a.Path, c.asset)
			}
			if a.Embedded != c.embedded {
				t.Errorf("Embedded = %v, quería %v", a.Embedded, c.embedded)
			}
		})
	}
}

func TestParserAssetSubdirectorio(t *testing.T) {
	fm := parseAt(t, "sub/a.go", assetSrc("logo.png", "logo.png"))
	if len(fm.Diagnostics) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", fm.Diagnostics)
	}
	if len(fm.Assets) != 1 || fm.Assets[0].Path != "sub/logo.png" {
		t.Fatalf("assets = %+v, quería sub/logo.png", fm.Assets)
	}
}

func TestParserOrigenesEnDirectivas(t *testing.T) {
	fm := parseSnippet(t, "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n//dicc:desc Descripcion larga\n//dicc:asset x.bin\n")
	if len(fm.Diagnostics) != 2 {
		t.Fatalf("diagnósticos = %v, quería dos", fm.Diagnostics)
	}
	if fm.Keys[0].Origin.Line == 0 || fm.Assets[0].Origin.Line == 0 {
		t.Errorf("orígenes en cero: key=%+v asset=%+v", fm.Keys[0].Origin, fm.Assets[0].Origin)
	}
}
