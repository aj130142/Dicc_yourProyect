package index

import (
	"reflect"
	"sort"
	"strconv"
	"testing"
)

func aggKey(id, file string, line int, deps ...string) Key {
	return Key{
		ID:     id,
		Deps:   deps,
		Origin: Origin{File: file, Symbol: "sym", Line: line},
	}
}

func aggVar(name, keyID, file string, line int) Var {
	return Var{
		KeyID:  keyID,
		Name:   name,
		Desc:   "desc",
		Origin: Origin{File: file, Symbol: "sym", Line: line},
	}
}

func aggAsset(path, keyID, file string, line int) Asset {
	return Asset{
		Path:   path,
		KeyID:  keyID,
		Origin: Origin{File: file, Symbol: "sym", Line: line},
	}
}

func aggFile(path string, keys []Key, vars []Var, assets []Asset) *FileModel {
	return &FileModel{Path: path, Keys: keys, Vars: vars, Assets: assets}
}

func runAggregate(t *testing.T, files ...*FileModel) (*ProjectModel, []Diagnostic) {
	t.Helper()
	m := map[string]*FileModel{}
	for _, f := range files {
		m[f.Path] = f
	}
	p, diags := Aggregate(m)
	if p == nil {
		t.Fatal("Aggregate devolvió nil")
	}
	return p, diags
}

func TestAggregateD007(t *testing.T) {
	a := aggFile("a.go",
		[]Key{aggKey("K", "a.go", 10, "M")},
		[]Var{aggVar("vA", "K", "a.go", 11)},
		[]Asset{aggAsset("x.png", "K", "a.go", 12)})
	b := aggFile("b.go",
		[]Key{aggKey("K", "b.go", 5, "MISSING")},
		[]Var{aggVar("vB", "K", "b.go", 6)},
		[]Asset{aggAsset("y.png", "K", "b.go", 7)})
	c := aggFile("c.go",
		[]Key{aggKey("M", "c.go", 1)},
		[]Var{aggVar("vC", "K", "c.go", 2)},
		nil)

	p, diags := runAggregate(t, a, b, c)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D007"}) {
		t.Fatalf("diagnósticos = %v, quería [D007]", got)
	}
	d := diags[0]
	if d.Severity != Error || d.File != "b.go" || d.Line != 5 {
		t.Errorf("D007 = %+v", d)
	}
	if d.Message != `key "K" duplicada (ya declarada en a.go:10)` {
		t.Errorf("mensaje = %q", d.Message)
	}
	if len(p.Keys) != 2 || p.Keys["K"].Origin.Line != 10 || p.Keys["M"] == nil {
		t.Fatalf("keys = %+v", p.Keys)
	}
	if len(p.Vars) != 2 || p.Vars[0].Name != "vA" || p.Vars[1].Name != "vC" {
		t.Errorf("vars = %+v", p.Vars)
	}
	if len(p.Assets) != 1 || p.Assets[0].Path != "x.png" {
		t.Errorf("assets = %+v", p.Assets)
	}
}

func TestAggregateD007IntraArchivo(t *testing.T) {
	d := aggFile("d.go",
		[]Key{aggKey("K", "d.go", 20), aggKey("K", "d.go", 30)},
		[]Var{aggVar("vD", "K", "d.go", 31)},
		nil)
	p, diags := runAggregate(t, d)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D007"}) {
		t.Fatalf("diagnósticos = %v, quería [D007]", got)
	}
	if diags[0].Line != 30 || diags[0].Message != `key "K" duplicada (ya declarada en d.go:20)` {
		t.Errorf("D007 = %+v", diags[0])
	}
	if len(p.Keys) != 1 || p.Keys["K"].Origin.Line != 20 {
		t.Errorf("keys = %+v", p.Keys)
	}
	if len(p.Vars) != 1 || p.Vars[0].Name != "vD" {
		t.Errorf("vars = %+v, quería conservar la del archivo ganador", p.Vars)
	}
}

func TestAggregateD009(t *testing.T) {
	a := aggFile("a.go", []Key{aggKey("A", "a.go", 3, "B", "MISS", "MISS")}, nil, nil)
	b := aggFile("b.go", []Key{aggKey("B", "b.go", 1)}, nil, nil)
	p, diags := runAggregate(t, a, b)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D009", "D009"}) {
		t.Fatalf("diagnósticos = %v, quería dos D009", got)
	}
	want := `dependencia "MISS" de "A" no existe`
	for _, d := range diags {
		if d.Severity != Error || d.File != "a.go" || d.Line != 3 || d.Message != want {
			t.Errorf("D009 = %+v", d)
		}
	}
	if len(p.Keys) != 2 {
		t.Errorf("keys = %+v", p.Keys)
	}
}

func TestAggregateD017(t *testing.T) {
	a := aggFile("a.go",
		[]Key{aggKey("K", "a.go", 1)},
		[]Var{aggVar("buena", "K", "a.go", 2), aggVar("mala", "NOPE", "a.go", 3)},
		nil)
	p, diags := runAggregate(t, a)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D017"}) {
		t.Fatalf("diagnósticos = %v, quería [D017]", got)
	}
	d := diags[0]
	if d.File != "a.go" || d.Line != 3 || d.Message != `var "mala" referencia key inexistente "NOPE"` {
		t.Errorf("D017 = %+v", d)
	}
	if len(p.Vars) != 1 || p.Vars[0].Name != "buena" {
		t.Errorf("vars = %+v", p.Vars)
	}
}

func TestAggregateD106(t *testing.T) {
	casos := []struct {
		name  string
		keys  []Key
		want  string
		lineA int
	}{
		{"dos", []Key{aggKey("A", "a.go", 1, "B"), aggKey("B", "a.go", 2, "A")}, "ciclo de dependencias: A → B → A", 1},
		{"autociclo", []Key{aggKey("A", "a.go", 4, "A")}, "ciclo de dependencias: A → A", 4},
		{"tres", []Key{aggKey("A", "a.go", 1, "B"), aggKey("B", "a.go", 2, "C"), aggKey("C", "a.go", 3, "A")}, "ciclo de dependencias: A → B → C → A", 1},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			f := aggFile("a.go", c.keys, nil, nil)
			_, diags := runAggregate(t, f)
			if got := codes(diags); !reflect.DeepEqual(got, []string{"D106"}) {
				t.Fatalf("diagnósticos = %v, quería [D106]", got)
			}
			d := diags[0]
			if d.Severity != Warning || d.Message != c.want || d.Line != c.lineA {
				t.Errorf("D106 = %+v", d)
			}
		})
	}
}

func TestAggregateSinDepsSinD106(t *testing.T) {
	keys := make([]Key, 1000)
	for i := range keys {
		keys[i] = aggKey("K"+strconv.Itoa(i), "a.go", i+1)
	}
	_, diags := runAggregate(t, aggFile("a.go", keys, nil, nil))
	if len(diags) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", diags)
	}
}

func TestAggregateD106MultiplesComponentes(t *testing.T) {
	f := aggFile("a.go", []Key{
		aggKey("A", "a.go", 1, "B"),
		aggKey("B", "a.go", 2, "A"),
		aggKey("C", "a.go", 3, "D"),
		aggKey("D", "a.go", 4, "C"),
	}, nil, nil)
	_, diags := runAggregate(t, f)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D106", "D106"}) {
		t.Fatalf("diagnósticos = %v, quería dos D106", got)
	}
	if diags[0].Message != "ciclo de dependencias: A → B → A" {
		t.Errorf("primer ciclo = %q", diags[0].Message)
	}
	if diags[1].Message != "ciclo de dependencias: C → D → C" || diags[1].Line != 3 {
		t.Errorf("segundo ciclo = %+v", diags[1])
	}
}

func TestAggregateD106VariosCiclosDeterminista(t *testing.T) {
	f := aggFile("a.go", []Key{
		aggKey("A", "a.go", 1, "B", "C"),
		aggKey("B", "a.go", 2, "A"),
		aggKey("C", "a.go", 3, "A"),
	}, nil, nil)
	_, diags := runAggregate(t, f)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D106"}) {
		t.Fatalf("diagnósticos = %v, quería un D106", got)
	}
	if diags[0].Message != "ciclo de dependencias: A → B → A" {
		t.Errorf("ciclo = %q", diags[0].Message)
	}
}

func TestAggregateFlattenOrden(t *testing.T) {
	a := aggFile("a.go",
		[]Key{aggKey("K", "a.go", 1)},
		[]Var{aggVar("v2", "K", "a.go", 10), aggVar("v0", "K", "a.go", 1)},
		[]Asset{aggAsset("a2.png", "K", "a.go", 20)})
	b := aggFile("b.go", nil,
		[]Var{aggVar("v1", "K", "b.go", 5)},
		[]Asset{aggAsset("a1.png", "K", "b.go", 4)})
	p, diags := runAggregate(t, a, b)
	if len(diags) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", diags)
	}
	var nombres []string
	for _, v := range p.Vars {
		nombres = append(nombres, v.Name)
	}
	if !reflect.DeepEqual(nombres, []string{"v0", "v2", "v1"}) {
		t.Errorf("vars = %v, quería [v0 v2 v1]", nombres)
	}
	var paths []string
	for _, a := range p.Assets {
		paths = append(paths, a.Path)
	}
	if !reflect.DeepEqual(paths, []string{"a2.png", "a1.png"}) {
		t.Errorf("assets = %v, quería [a2.png a1.png]", paths)
	}
}

func TestAggregateNoRepiteDiagnosticosDelParser(t *testing.T) {
	fm := &FileModel{
		Path:        "a.go",
		Diagnostics: []Diagnostic{{Code: "D005", Severity: Error}},
	}
	p, diags := runAggregate(t, fm)
	if len(diags) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", diags)
	}
	if len(fm.Diagnostics) != 1 || fm.Diagnostics[0].Code != "D005" {
		t.Errorf("diagnósticos del parser alterados: %v", fm.Diagnostics)
	}
	if p.Files["a.go"] != fm {
		t.Error("ProjectModel.Files no conserva el FileModel")
	}
}

func TestAggregateDeterminismo(t *testing.T) {
	construir := func() map[string]*FileModel {
		a := aggFile("a.go",
			[]Key{aggKey("K", "a.go", 10, "M")},
			[]Var{aggVar("vA", "K", "a.go", 11)},
			[]Asset{aggAsset("x.png", "K", "a.go", 12)})
		b := aggFile("b.go",
			[]Key{aggKey("K", "b.go", 5)},
			[]Var{aggVar("vB", "K", "b.go", 6)},
			nil)
		c := aggFile("c.go",
			[]Key{aggKey("M", "c.go", 1)},
			[]Var{aggVar("vC", "M", "c.go", 2)},
			nil)
		return map[string]*FileModel{"a.go": a, "b.go": b, "c.go": c}
	}

	p1, d1 := Aggregate(construir())
	p2, d2 := Aggregate(construir())

	keyIDs1 := make([]string, 0, len(p1.Keys))
	for id := range p1.Keys {
		keyIDs1 = append(keyIDs1, id)
	}
	sort.Strings(keyIDs1)
	keyIDs2 := make([]string, 0, len(p2.Keys))
	for id := range p2.Keys {
		keyIDs2 = append(keyIDs2, id)
	}
	sort.Strings(keyIDs2)
	if !reflect.DeepEqual(keyIDs1, keyIDs2) {
		t.Fatalf("keys difieren: %v vs %v", keyIDs1, keyIDs2)
	}
	if !reflect.DeepEqual(varProjection(p1.Vars), varProjection(p2.Vars)) {
		t.Fatalf("vars difieren: %+v vs %+v", p1.Vars, p2.Vars)
	}
	if !reflect.DeepEqual(assetProjection(p1.Assets), assetProjection(p2.Assets)) {
		t.Fatalf("assets difieren")
	}
	if !reflect.DeepEqual(diagProjection(d1), diagProjection(d2)) {
		t.Fatalf("diagnósticos difieren: %+v vs %+v", d1, d2)
	}
}

func varProjection(vs []Var) [][3]string {
	out := make([][3]string, 0, len(vs))
	for _, v := range vs {
		out = append(out, [3]string{v.Origin.File, strconv.Itoa(v.Origin.Line), v.Name})
	}
	return out
}

func assetProjection(as []Asset) [][3]string {
	out := make([][3]string, 0, len(as))
	for _, a := range as {
		out = append(out, [3]string{a.Origin.File, strconv.Itoa(a.Origin.Line), a.Path})
	}
	return out
}

func diagProjection(ds []Diagnostic) [][3]string {
	out := make([][3]string, 0, len(ds))
	for _, d := range ds {
		out = append(out, [3]string{d.Code, d.File, d.Message})
	}
	return out
}

func TestAggregateNilFileModel(t *testing.T) {
	p, diags := Aggregate(map[string]*FileModel{"a.go": nil})
	if p == nil || len(diags) != 0 {
		t.Fatalf("Aggregate nil = %+v / %v", p, diags)
	}
	if p.Keys == nil || len(p.Keys) != 0 {
		t.Errorf("keys = %+v, quería mapa vacío no nil", p.Keys)
	}
	if len(p.Vars) != 0 || len(p.Assets) != 0 {
		t.Errorf("vars=%+v assets=%+v, quería vacíos", p.Vars, p.Assets)
	}
	if _, ok := p.Files["a.go"]; !ok {
		t.Error("Files no conserva la clave de la entrada nil")
	}
}

func TestAggregateNilMezcladoConValido(t *testing.T) {
	a := aggFile("a.go",
		[]Key{aggKey("K", "a.go", 1)},
		[]Var{aggVar("vA", "K", "a.go", 2)},
		nil)
	m := map[string]*FileModel{"a.go": a, "b.go": nil}
	p, diags := Aggregate(m)
	if len(diags) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", diags)
	}
	if len(p.Keys) != 1 || p.Keys["K"].Origin.Line != 1 {
		t.Errorf("keys = %+v", p.Keys)
	}
	if len(p.Vars) != 1 || p.Vars[0].Name != "vA" {
		t.Errorf("vars = %+v, quería vA", p.Vars)
	}
	if _, ok := p.Files["b.go"]; !ok {
		t.Error("Files no conserva la entrada nil")
	}
}
