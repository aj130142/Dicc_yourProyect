package index

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Invariante: todo símbolo Go declarado en la línea siguiente a un grupo se
// asocia sin panic, incluidas formas de receptor y campos embebidos.
func TestParserReceiversYEmbebidos(t *testing.T) {
	src := `package main

type T struct{}
type pkg struct{}
type S struct {
	//dicc:key DOM.SUB.CORE.CAMPO
	//dicc:desc Descripción del campo embebido
	X[Y]
	X2[Y, Z]
	*pkg.Z
	int
}

//dicc:key DOM.SUB.CORE.PAREN
//dicc:desc Descripción del receptor parentizado
func (r (T)) Paren() {}

//dicc:key DOM.SUB.CORE.INDEX
//dicc:desc Descripción del receptor genérico simple
func (r T[A]) Index() {}

//dicc:key DOM.SUB.CORE.IDXLIST
//dicc:desc Descripción del receptor genérico múltiple
func (r T[A, B]) IndexList() {}

//dicc:key DOM.SUB.CORE.SEL
//dicc:desc Descripción del receptor con selector
func (r *pkg.T) Selector() {}
`
	dir := t.TempDir()
	abs := filepath.Join(dir, "main.go")
	if err := os.WriteFile(abs, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	fm, err := ParseFile(abs, "main.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range fm.Diagnostics {
		if d.Code == "D018" {
			t.Fatalf("D018 inesperado: %+v", d)
		}
	}
	want := map[string]string{
		"DOM.SUB.CORE.CAMPO":   "S.X",
		"DOM.SUB.CORE.PAREN":   "T.Paren",
		"DOM.SUB.CORE.INDEX":   "T.Index",
		"DOM.SUB.CORE.IDXLIST": "T.IndexList",
		"DOM.SUB.CORE.SEL":     "T.Selector",
	}
	for _, k := range fm.Keys {
		if want[k.ID] != k.Origin.Symbol {
			t.Errorf("%s: símbolo = %q, quería %q", k.ID, k.Origin.Symbol, want[k.ID])
		}
	}
	if len(fm.Keys) != len(want) {
		t.Fatalf("keys = %d, quería %d", len(fm.Keys), len(want))
	}
}

// Invariante: un bloque sin símbolo Go en la línea siguiente emite D006 pero
// no descarta la key ni pánica.
func TestParserKeySinSimboloNoPanica(t *testing.T) {
	src := `package main

//dicc:key DOM.SUB.CORE.SUELTA
//dicc:desc Descripción suficientemente larga
`
	dir := t.TempDir()
	abs := filepath.Join(dir, "main.go")
	if err := os.WriteFile(abs, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	fm, err := ParseFile(abs, "main.go")
	if err != nil {
		t.Fatal(err)
	}
	var codes []string
	for _, d := range fm.Diagnostics {
		codes = append(codes, d.Code)
		if strings.Contains(d.Message, "\n") {
			t.Errorf("diagnóstico multilínea: %q", d.Message)
		}
	}
	if !strings.Contains(strings.Join(codes, ","), "D006") {
		t.Fatalf("códigos = %v, quería D006", codes)
	}
	if len(fm.Keys) != 1 {
		t.Fatalf("keys = %d, quería 1", len(fm.Keys))
	}
}
