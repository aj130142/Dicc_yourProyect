package index

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestFormatLSPlain(t *testing.T) {
	keys := []*Key{
		{ID: "A.B.C.D", Desc: `x"y\z	w`, Estado: "hecho", Origin: Origin{File: "f.go", Line: 1}},
		{ID: "A.B.C.E", Desc: "", Origin: Origin{File: "g.go", Line: 2}},
	}
	got, err := FormatLS(keys, "plain")
	if err != nil {
		t.Fatal(err)
	}
	want := "A.B.C.D\tf.go:1\t\"x\\\"y\\\\z\\tw\"\thecho\n" +
		"A.B.C.E\tg.go:2\t\"\"\t\n"
	if got != want {
		t.Fatalf("LS plain = %q, quería %q", got, want)
	}
}

func TestEscapePath(t *testing.T) {
	casos := []struct{ in, want string }{
		{"src/a.go", "src/a.go"},
		{`src/a\b.go`, `src/a\\b.go`},
		{"src/a\tb.go", `src/a\tb.go`},
		{"src/a\nb.go", `src/a\nb.go`},
		{"src/a\rb.go", `src/a\rb.go`},
	}
	for _, c := range casos {
		if got := EscapePath(c.in); got != c.want {
			t.Errorf("EscapePath(%q) = %q, quería %q", c.in, got, c.want)
		}
	}
}

func TestFormatPathsEscapanControles(t *testing.T) {
	k := &Key{
		ID:     "DOM.SUB.CORE.ALFA",
		Desc:   "Desc",
		Estado: "hecho",
		Origin: Origin{File: "src/a\nb.go", Line: 3, Symbol: "ALFA"},
	}

	ls, err := FormatLS([]*Key{k}, "plain")
	if err != nil {
		t.Fatal(err)
	}
	if want := "DOM.SUB.CORE.ALFA\tsrc/a\\nb.go:3\t\"Desc\"\thecho\n"; ls != want {
		t.Fatalf("LS = %q, quería %q", ls, want)
	}

	find, err := FormatFind([]*Key{k}, "plain")
	if err != nil {
		t.Fatal(err)
	}
	if want := "DOM.SUB.CORE.ALFA\tsrc/a\\nb.go:3\t\"Desc\"\n"; find != want {
		t.Fatalf("Find = %q, quería %q", find, want)
	}

	get, err := FormatGet(k, nil, "plain")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(get, "Origen: src/a\\nb.go:3 (ALFA)\n") {
		t.Fatalf("Get = %q", get)
	}

	if path := FormatPath(k); path != "src/a\\nb.go:3\n" {
		t.Fatalf("Path = %q", path)
	}

	if keys := FormatKeysPlain([]*Key{k}); keys != "DOM.SUB.CORE.ALFA\tsrc/a\\nb.go:3\n" {
		t.Fatalf("Keys plain = %q", keys)
	}

	tree := FormatKeysTree([]*Key{k})
	if !strings.HasSuffix(tree, "  src/a\\nb.go:3\n") {
		t.Fatalf("Tree = %q", tree)
	}
}

func TestFormatTOONPathConNewline(t *testing.T) {
	k := &Key{
		ID:     "DOM.SUB.CORE.ALFA",
		Desc:   "Desc",
		Estado: "hecho",
		Origin: Origin{File: "src/a\nb.go", Line: 3},
	}
	got, err := FormatLS([]*Key{k}, "toon")
	if err != nil {
		t.Fatal(err)
	}
	want := "keys[1]{id,file,line,desc,estado}:\n" +
		"  DOM.SUB.CORE.ALFA,\"src/a\\nb.go\",3,\"Desc\",hecho\n"
	if got != want {
		t.Fatalf("TOON = %q, quería %q", got, want)
	}
}

func TestFormatFindPlain(t *testing.T) {
	keys := []*Key{{ID: "A.B.C.D", Desc: "desc", Estado: "hecho", Origin: Origin{File: "f.go", Line: 1}}}
	got, err := FormatFind(keys, "plain")
	if err != nil {
		t.Fatal(err)
	}
	if got != "A.B.C.D\tf.go:1\t\"desc\"\n" {
		t.Fatalf("Find plain = %q", got)
	}
}

func TestFormatLSJSON(t *testing.T) {
	keys := []*Key{
		{ID: "A.B.C.D", Desc: "desc", Estado: "", Origin: Origin{File: "f.go", Line: 1}},
	}
	got, err := FormatLS(keys, "json")
	if err != nil {
		t.Fatal(err)
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(got), &arr); err != nil {
		t.Fatal(err)
	}
	if len(arr) != 1 || arr[0]["id"] != "A.B.C.D" || arr[0]["file"] != "f.go" ||
		arr[0]["line"].(float64) != 1 || arr[0]["desc"] != "desc" {
		t.Fatalf("JSON = %+v", arr)
	}
	if _, ok := arr[0]["estado"]; ok {
		t.Fatal("estado vacío no se omitió")
	}
	if !strings.HasSuffix(got, "\n") {
		t.Fatal("JSON sin \\n final")
	}

	vacio, err := FormatLS(nil, "json")
	if err != nil || vacio != "[]\n" {
		t.Fatalf("JSON vacío = %q, %v", vacio, err)
	}
}

func TestFormatTOON(t *testing.T) {
	keys := []*Key{
		{ID: "A.B.C.D", Desc: `x"y\z	w`, Estado: "", Origin: Origin{File: "src/a.go", Line: 1}},
		{ID: "A.B.C.E", Desc: "", Estado: "en progreso", Origin: Origin{File: "b.go", Line: 2}},
	}
	got, err := FormatLS(keys, "toon")
	if err != nil {
		t.Fatal(err)
	}
	want := "keys[2]{id,file,line,desc,estado}:\n" +
		"  A.B.C.D,src/a.go,1,\"x\\\"y\\\\z\\tw\",\n" +
		"  A.B.C.E,b.go,2,\"\",\"en progreso\"\n"
	if got != want {
		t.Fatalf("TOON = %q, quería %q", got, want)
	}

	vacio, err := FormatLS(nil, "toon")
	if err != nil || vacio != "keys[0]{id,file,line,desc,estado}:\n" {
		t.Fatalf("TOON vacío = %q, %v", vacio, err)
	}
}

func TestFormatGetPlain(t *testing.T) {
	k := &Key{
		ID:     "DOM.SUB.CORE.A",
		Desc:   "Desc",
		Estado: "hecho",
		Fase:   "beta",
		Notas:  []string{"n1", "n2"},
		Deps:   []string{"X.Y.Z.W", "Q.R.S.T"},
		Assets: []string{"src/logo.txt"},
		Origin: Origin{File: "src/a.go", Line: 10, Symbol: "A"},
	}
	vars := []Var{
		{KeyID: "DOM.SUB.CORE.A", Name: "v", Desc: "desc v"},
	}
	got, err := FormatGet(k, vars, "plain")
	if err != nil {
		t.Fatal(err)
	}
	want := "Key: DOM.SUB.CORE.A\n" +
		"Desc: Desc\n" +
		"Estado: hecho\n" +
		"Fase: beta\n" +
		"Origen: src/a.go:10 (A)\n" +
		"Deps: X.Y.Z.W, Q.R.S.T\n" +
		"Assets: src/logo.txt\n" +
		"Notas:\n  - n1\n  - n2\n" +
		"Variables:\n  - v: desc v\n"
	if got != want {
		t.Fatalf("Get plain = %q, quería %q", got, want)
	}

	minimo := &Key{ID: "A.B.C.D", Origin: Origin{File: "f.go", Line: 3}}
	got, err = FormatGet(minimo, nil, "plain")
	if err != nil {
		t.Fatal(err)
	}
	if got != "Key: A.B.C.D\nOrigen: f.go:3\n" {
		t.Fatalf("Get mínimo = %q", got)
	}
}

func TestFormatGetJSON(t *testing.T) {
	k := &Key{
		ID:     "DOM.SUB.CORE.A",
		Desc:   "Desc",
		Estado: "hecho",
		Origin: Origin{File: "src/a.go", Line: 10, Symbol: "A"},
	}
	got, err := FormatGet(k, []Var{{KeyID: k.ID, Name: "v", Desc: "dv"}}, "json")
	if err != nil {
		t.Fatal(err)
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(got), &obj); err != nil {
		t.Fatal(err)
	}
	if obj["id"] != k.ID || obj["desc"] != "Desc" || obj["file"] != "src/a.go" ||
		obj["line"].(float64) != 10 || obj["estado"] != "hecho" || obj["simbolo"] != "A" {
		t.Fatalf("JSON get = %+v", obj)
	}
	vars, ok := obj["vars"].([]any)
	if !ok || len(vars) != 1 {
		t.Fatalf("vars = %+v", obj["vars"])
	}
	v := vars[0].(map[string]any)
	if v["name"] != "v" || v["desc"] != "dv" {
		t.Fatalf("var = %+v", v)
	}
	for _, omitido := range []string{"fase", "notas", "deps", "assets"} {
		if _, ok := obj[omitido]; ok {
			t.Errorf("%s no se omitió", omitido)
		}
	}
}

func TestFormatPath(t *testing.T) {
	k := &Key{ID: "A.B.C.D", Origin: Origin{File: "f.go", Line: 7, Symbol: "X"}}
	if got := FormatPath(k); got != "f.go:7\n" {
		t.Fatalf("Path = %q", got)
	}
}

func TestSortedAndFind(t *testing.T) {
	k1 := &Key{ID: "B.B.B.B", Desc: "Alpha"}
	k2 := &Key{ID: "A.A.A.A", Desc: "beta"}
	p := &ProjectModel{Keys: map[string]*Key{k1.ID: k1, k2.ID: k2}}
	keys := SortedKeys(p)
	if len(keys) != 2 || keys[0].ID != "A.A.A.A" || keys[1].ID != "B.B.B.B" {
		t.Fatalf("SortedKeys = %+v", keys)
	}
	if got := FindKeys(p, "ALPHA"); len(got) != 1 || got[0].ID != "B.B.B.B" {
		t.Fatalf("FindKeys por desc = %+v", got)
	}
	if got := FindKeys(p, "a.a.a"); len(got) != 1 || got[0].ID != "A.A.A.A" {
		t.Fatalf("FindKeys por id = %+v", got)
	}
	if got := FindKeys(p, "zzz"); len(got) != 0 {
		t.Fatalf("FindKeys sin match = %+v", got)
	}
	if !reflect.DeepEqual(VarsForKey(&ProjectModel{Vars: []Var{{KeyID: "X", Name: "v"}}}, "X"), []Var{{KeyID: "X", Name: "v"}}) {
		t.Fatal("VarsForKey")
	}
}
