package index

import (
	"reflect"
	"strings"
	"testing"
)

func TestRegressionEmbedPrefixBoundary(t *testing.T) {
	casos := []struct {
		name string
		line string
	}{
		{"embedded", "//go:embedded static"},
		{"embedx", "//go:embedx ded"},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			src := "package main\n\n" + c.line + "\nvar _ = 0\n\n" +
				"//dicc:key DOM.SUB.CORE.A\n//dicc:desc Descripcion larga\n//dicc:asset static/x.bin\nfunc F() {}\n"
			fm := parseSnippet(t, src)
			if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D105"}) {
				t.Fatalf("diagnósticos = %v, quería [D105]", got)
			}
			if len(fm.Assets) != 1 || fm.Assets[0].Embedded {
				t.Fatalf("asset = %+v, quería Embedded=false", fm.Assets)
			}
		})
	}
}

func TestRegressionEmbedDotRaiz(t *testing.T) {
	src := "package main\n\n//go:embed .\nvar _ = 0\n\n" +
		"//dicc:key DOM.SUB.CORE.A\n//dicc:desc Descripcion larga\n//dicc:asset static/x.bin\nfunc F() {}\n"
	fm := parseSnippet(t, src)
	if len(fm.Diagnostics) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", fm.Diagnostics)
	}
	if len(fm.Assets) != 1 || !fm.Assets[0].Embedded {
		t.Fatalf("asset = %+v, quería Embedded=true", fm.Assets)
	}
}

func TestRegressionEmbedDotNoCubreEscape(t *testing.T) {
	src := "package main\n\n//go:embed ./\nvar _ = 0\n\n" +
		"//dicc:key DOM.SUB.CORE.A\n//dicc:desc Descripcion larga\n//dicc:asset ../x.bin\nfunc F() {}\n"
	fm := parseSnippet(t, src)
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D105"}) {
		t.Fatalf("diagnósticos = %v, quería [D105]", got)
	}
}

func TestRegressionEmbedComillas(t *testing.T) {
	casos := []struct{ embed, asset string }{
		{`"my file.txt"`, "my file.txt"},
		{`all:"my dir"`, "my dir/x"},
	}
	for _, c := range casos {
		fm := parseSnippet(t, assetSrc(c.embed, c.asset))
		if len(fm.Diagnostics) != 0 {
			t.Fatalf("embed=%s asset=%s: diagnósticos = %v, quería ninguno", c.embed, c.asset, fm.Diagnostics)
		}
		if len(fm.Assets) != 1 || !fm.Assets[0].Embedded {
			t.Fatalf("embed=%s asset=%s: assets = %+v, quería Embedded=true", c.embed, c.asset, fm.Assets)
		}
	}
}

func TestRegressionReceptorParentizado(t *testing.T) {
	src := "package main\n\ntype T struct{}\n\n" +
		"//dicc:key DOM.SUB.CORE.M\n//dicc:desc Descripcion larga\nfunc (t (T)) M() {}\n"
	fm := parseSnippet(t, src)
	if len(fm.Diagnostics) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", fm.Diagnostics)
	}
	if len(fm.Keys) != 1 || fm.Keys[0].Origin.Symbol != "T.M" {
		t.Fatalf("keys = %+v, quería símbolo T.M", fm.Keys)
	}
}

func TestRegressionInterfaceEmbebidaNoEsMetodo(t *testing.T) {
	src := "package main\n\ntype Other interface{}\n\ntype I interface {\n" +
		"//dicc:key DOM.SUB.CORE.E\n//dicc:desc Descripcion larga\nOther\n}\n"
	fm := parseSnippet(t, src)
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D006"}) {
		t.Fatalf("diagnósticos = %v, quería [D006]", got)
	}
	if len(fm.Keys) != 1 || fm.Keys[0].Origin.Symbol != "" || fm.Keys[0].Origin.Line == 0 {
		t.Fatalf("key = %+v, quería Symbol vacío y origen en la directiva", fm.Keys)
	}

	control := "package main\n\ntype I interface {\n" +
		"//dicc:key DOM.SUB.CORE.M\n//dicc:desc Descripcion larga\nM()\n}\n"
	fmc := parseSnippet(t, control)
	if len(fmc.Diagnostics) != 0 || fmc.Keys[0].Origin.Symbol != "M" {
		t.Fatalf("control = %+v / %+v, quería símbolo M sin diagnósticos", fmc.Diagnostics, fmc.Keys)
	}
}

func TestRegressionAsociacionUnaLineaPrefiereExterno(t *testing.T) {
	casos := []struct {
		name string
		decl string
		want string
	}{
		{"struct", "type S struct{ X int }", "S"},
		{"interface", "type I interface{ M() }", "I"},
		{"const", "const (A = 1)", "A"},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			src := "package main\n\n//dicc:key DOM.SUB.CORE.K\n//dicc:desc Descripcion larga\n" + c.decl + "\n"
			fm := parseSnippet(t, src)
			if len(fm.Diagnostics) != 0 {
				t.Fatalf("diagnósticos = %v, quería ninguno", fm.Diagnostics)
			}
			if len(fm.Keys) != 1 || fm.Keys[0].Origin.Symbol != c.want {
				t.Fatalf("símbolo = %+v, quería %q", fm.Keys, c.want)
			}
		})
	}
}

func TestRegressionVarSinPadreNiSimbolo(t *testing.T) {
	fm := parseSnippet(t, "package main\n\n//dicc:var x Desc\n")
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D006", "D014"}) {
		t.Fatalf("diagnósticos = %v, quería [D006 D014]", got)
	}
	if len(fm.Vars) != 0 {
		t.Fatalf("vars = %+v, quería ninguna", fm.Vars)
	}
}

func TestRegressionVarSinPadreConSimbolo(t *testing.T) {
	fm := parseSnippet(t, "package main\n\n//dicc:var x Desc\nvar x int\n")
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D014"}) {
		t.Fatalf("diagnósticos = %v, quería [D014]", got)
	}
	if len(fm.Vars) != 0 {
		t.Fatalf("vars = %+v, quería ninguna", fm.Vars)
	}
}

func TestRegressionVarSinSimboloConPadre(t *testing.T) {
	src := "package main\n\n//dicc:key DOM.SUB.CORE.F\n//dicc:desc Descripcion larga\nfunc F() {\n" +
		"//dicc:var x Desc\nreturn\n}\n"
	fm := parseSnippet(t, src)
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D006"}) {
		t.Fatalf("diagnósticos = %v, quería [D006]", got)
	}
	if len(fm.Vars) != 1 || fm.Vars[0].KeyID != "DOM.SUB.CORE.F" || fm.Vars[0].Name != "x" {
		t.Fatalf("vars = %+v, quería la var conservada con padre F", fm.Vars)
	}
}

func TestRegressionKeySinArgumento(t *testing.T) {
	fm := parseSnippet(t, "package main\n\n//dicc:key\n//dicc:desc Descripcion larga\nfunc F() {}\n")
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D005", "D014"}) {
		t.Fatalf("diagnósticos = %v, quería [D005 D014]", got)
	}
	if len(fm.Keys) != 0 {
		t.Fatalf("keys = %+v, quería ninguna", fm.Keys)
	}
}

func TestRegressionKeySinArgumentoConVarExplicita(t *testing.T) {
	src := "package main\n\n//dicc:key\n//dicc:var DOM.SUB.CORE.X v Desc\nfunc F() {}\n"
	fm := parseSnippet(t, src)
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D005"}) {
		t.Fatalf("diagnósticos = %v, quería [D005]", got)
	}
	if len(fm.Keys) != 0 || len(fm.Vars) != 1 {
		t.Fatalf("keys=%+v vars=%+v, quería 0 keys y 1 var", fm.Keys, fm.Vars)
	}
}

func TestRegressionEstadoVacioNoConsumeRepeticion(t *testing.T) {
	src := "package main\n\n//dicc:key DOM.SUB.CORE.A\n//dicc:desc Descripcion larga\n" +
		"//dicc:estado\n//dicc:estado hecho\nfunc F() {}\n"
	fm := parseSnippet(t, src)
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D005"}) {
		t.Fatalf("diagnósticos = %v, quería [D005]", got)
	}
	if len(fm.Keys) != 1 || fm.Keys[0].Estado != "hecho" {
		t.Fatalf("keys = %+v, quería Estado hecho", fm.Keys)
	}
}

func TestRegressionBlankIdentifier(t *testing.T) {
	src := "package main\n\n//dicc:key DOM.SUB.CORE.B\n//dicc:desc Descripcion larga\nvar _ = 0\n"
	fm := parseSnippet(t, src)
	if len(fm.Diagnostics) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", fm.Diagnostics)
	}
	if len(fm.Keys) != 1 || fm.Keys[0].Origin.Symbol != "_" {
		t.Fatalf("keys = %+v, quería símbolo _", fm.Keys)
	}
}

func TestRegressionLineDirectivePosicionFisica(t *testing.T) {
	src := "package main\n\n//line foo.go:100\n//dicc:key DOM.SUB.CORE.A\n//dicc:desc corta\nfunc F() {}\n"
	fm := parseSnippet(t, src)
	if got := codes(fm.Diagnostics); !reflect.DeepEqual(got, []string{"D102"}) {
		t.Fatalf("diagnósticos = %v, quería [D102]", got)
	}
	d := fm.Diagnostics[0]
	if d.Line != 5 {
		t.Errorf("línea D102 = %d, quería 5 (física)", d.Line)
	}
	if len(fm.Keys) != 1 || fm.Keys[0].Origin.Line != 6 {
		t.Errorf("origen = %+v, quería línea 6", fm.Keys)
	}

	d18 := parseSnippet(t, "package main\n\n//line foo.go:100\nfunc {\n")
	if got := codes(d18.Diagnostics); !reflect.DeepEqual(got, []string{"D018"}) {
		t.Fatalf("diagnósticos = %v, quería [D018]", got)
	}
	if d18.Diagnostics[0].Line != 4 {
		t.Errorf("línea D018 = %d, quería 4 (física)", d18.Diagnostics[0].Line)
	}
	if strings.Contains(d18.Diagnostics[0].Message, "foo.go") {
		t.Errorf("D018 usó el nombre ajustado: %q", d18.Diagnostics[0].Message)
	}
}
