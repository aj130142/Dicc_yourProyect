package index

import (
	"encoding/json"
	"strings"
	"testing"
)

// Invariante #7: todo --json produce JSON válido; lista vacía es [].
func TestFormatFindJSONYTOON(t *testing.T) {
	keys := []*Key{{ID: "A.B.C.D", Desc: "desc", Estado: "hecho", Origin: Origin{File: "f.go", Line: 1}}}

	j, err := FormatFind(keys, "json")
	if err != nil {
		t.Fatal(err)
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(j), &arr); err != nil {
		t.Fatalf("JSON inválido: %v (%q)", err, j)
	}
	if len(arr) != 1 || arr[0]["estado"] != "hecho" {
		t.Fatalf("Find JSON = %+v", arr)
	}

	toon, err := FormatFind(keys, "toon")
	if err != nil {
		t.Fatal(err)
	}
	want := "keys[1]{id,file,line,desc,estado}:\n  A.B.C.D,f.go,1,\"desc\",hecho\n"
	if toon != want {
		t.Fatalf("Find TOON = %q, quería %q", toon, want)
	}

	vacioJ, err := FormatFind(nil, "json")
	if err != nil || vacioJ != "[]\n" {
		t.Fatalf("Find JSON vacío = %q, %v", vacioJ, err)
	}
	vacioT, err := FormatFind(nil, "toon")
	if err != nil || vacioT != "keys[0]{id,file,line,desc,estado}:\n" {
		t.Fatalf("Find TOON vacío = %q, %v", vacioT, err)
	}
}

// Invariante #7: formato desconocido es error, nunca salida parcial.
func TestFormatsDesconocidos(t *testing.T) {
	k := &Key{ID: "A.B.C.D", Origin: Origin{File: "f.go", Line: 1}}
	if _, err := FormatLS([]*Key{k}, "xml"); err == nil {
		t.Fatal("FormatLS aceptó formato desconocido")
	}
	if _, err := FormatFind([]*Key{k}, "xml"); err == nil {
		t.Fatal("FormatFind aceptó formato desconocido")
	}
	if _, err := FormatGet(k, nil, "xml"); err == nil {
		t.Fatal("FormatGet aceptó formato desconocido")
	}
}

// Invariante #7: FormatKeysJSON vacío es [] y escapa newlines vía JSON.
func TestFormatKeysJSONDirecto(t *testing.T) {
	vacio, err := FormatKeysJSON(nil)
	if err != nil || vacio != "[]\n" {
		t.Fatalf("JSON vacío = %q, %v", vacio, err)
	}

	keys := []*Key{{ID: "A.B.C.D", Origin: Origin{File: "a\nb.go", Line: 3}}}
	out, err := FormatKeysJSON(keys)
	if err != nil {
		t.Fatal(err)
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(out), &arr); err != nil {
		t.Fatalf("JSON inválido: %v (%q)", err, out)
	}
	if arr[0]["file"] != "a\nb.go" {
		t.Fatalf("file = %q", arr[0]["file"])
	}
	if !strings.HasSuffix(out, "\n") {
		t.Fatal("JSON sin \\n final")
	}
}

// Invariante #8: Contains describe el primer nivel no declarado.
func TestContainsFronteras(t *testing.T) {
	tax := &Taxonomy{Dominios: map[string]Dominio{
		"A": {Subdominios: map[string]Subdominio{
			"B": {Conceptos: map[string]Concepto{"C": {}}},
		}},
	}}
	casos := []struct {
		key      string
		ok       bool
		contiene string
	}{
		{"A.B.C", true, ""},
		{"A.B.C.D", true, ""},
		{"A", false, `subdominio ""`},
		{"A.B", false, `concepto ""`},
		{"A.B.X", false, `concepto "X"`},
		{"A.X.C", false, `subdominio "X"`},
		{"X.B.C", false, `dominio "X"`},
	}
	for _, c := range casos {
		ok, detalle := tax.Contains(c.key)
		if ok != c.ok || detalle != c.contiene {
			t.Errorf("Contains(%q) = %v, %q; quería %v, %q", c.key, ok, detalle, c.ok, c.contiene)
		}
	}
}

// Invariante: positiveInt solo acepta enteros positivos representables.
func TestPositiveIntVariantes(t *testing.T) {
	casos := []struct {
		in   any
		want int
		ok   bool
	}{
		{int64(0), 0, false},
		{int64(-3), 0, false},
		{int64(7), 7, true},
		{int(9), 9, true},
		{0, 0, false},
		{"x", 0, false},
		{1.5, 0, false},
	}
	for _, c := range casos {
		got, ok := positiveInt(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("positiveInt(%v) = %d, %v; quería %d, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}
