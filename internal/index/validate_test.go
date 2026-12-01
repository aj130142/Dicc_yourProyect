package index

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func valKey(id, file string, line int) Key {
	return Key{
		ID:     id,
		Origin: Origin{File: file, Symbol: "sym", Line: line},
	}
}

func valProject(keys ...Key) *ProjectModel {
	m := map[string]*Key{}
	for i := range keys {
		m[keys[i].ID] = &keys[i]
	}
	return &ProjectModel{Keys: m}
}

func valAsset(rel, file string, line int) Asset {
	return Asset{
		Path:   rel,
		Origin: Origin{File: file, Symbol: "sym", Line: line},
	}
}

func taxCon(conceptos ...string) *Taxonomy {
	t := &Taxonomy{Dominios: map[string]Dominio{}}
	for _, id := range conceptos {
		segs := strings.Split(id, ".")
		if len(segs) != 3 {
			continue
		}
		d := t.Dominios[segs[0]]
		if d.Subdominios == nil {
			d.Subdominios = map[string]Subdominio{}
		}
		s := d.Subdominios[segs[1]]
		if s.Conceptos == nil {
			s.Conceptos = map[string]Concepto{}
		}
		s.Conceptos[segs[2]] = Concepto{}
		d.Subdominios[segs[1]] = s
		t.Dominios[segs[0]] = d
	}
	return t
}

func TestValidateD010(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "existe.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sub", "txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(root, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}

	p := &ProjectModel{Assets: []Asset{
		valAsset("existe.txt", "a.go", 1),
		valAsset("sub/txt", "a.go", 2),
		valAsset("falta.txt", "a.go", 3),
		valAsset("/absoluta.txt", "a.go", 4),
		valAsset("../escape.txt", "a.go", 5),
		valAsset("..", "a.go", 6),
		valAsset("subdir", "a.go", 7),
	}}
	diags := Validate(p, &Taxonomy{Dominios: map[string]Dominio{}}, root)
	want := []string{
		`asset "falta.txt" no existe en disco`,
		`asset "/absoluta.txt" no existe en disco`,
		`asset "../escape.txt" no existe en disco`,
		`asset ".." no existe en disco`,
	}
	if len(diags) != len(want) {
		t.Fatalf("diagnósticos = %v, quería %d", diags, len(want))
	}
	for i, d := range diags {
		if d.Code != "D010" || d.Severity != Error || d.File != "a.go" || d.Message != want[i] {
			t.Errorf("diag[%d] = %+v", i, d)
		}
	}
	if diags[0].Line != 3 || diags[1].Line != 4 || diags[2].Line != 5 || diags[3].Line != 6 {
		t.Errorf("líneas D010 = %v", diags)
	}
}

func TestValidateMissingCorta(t *testing.T) {
	root := t.TempDir()
	p := &ProjectModel{
		Keys:   valProject(valKey("X.Y.Z.W", "a.go", 1)).Keys,
		Assets: []Asset{valAsset("falta.txt", "a.go", 2)},
	}
	diags := Validate(p, &Taxonomy{Missing: true, Dominios: map[string]Dominio{}}, root)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D010"}) {
		t.Fatalf("diagnósticos = %v, quería solo [D010]", got)
	}
}

func TestValidateNilTaxonomy(t *testing.T) {
	root := t.TempDir()
	p := &ProjectModel{
		Keys:   valProject(valKey("X.Y.Z.W", "a.go", 1)).Keys,
		Assets: []Asset{valAsset("falta.txt", "a.go", 2)},
	}
	diags := Validate(p, nil, root)
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D010"}) {
		t.Fatalf("diagnósticos = %v, quería solo [D010]", got)
	}
}

func TestValidateD011B(t *testing.T) {
	vacia := &Taxonomy{Dominios: map[string]Dominio{}}
	p := valProject(
		valKey("A.B.C.X", "a.go", 1),
		valKey("A.B.C.Y", "a.go", 2),
		valKey("A.B.C.Z", "a.go", 3),
	)
	diags := Validate(p, vacia, t.TempDir())
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D011"}) {
		t.Fatalf("diagnósticos = %v, quería [D011]", got)
	}
	d := diags[0]
	if d.Severity != Error || d.File != taxonomyFile || d.Line != 0 ||
		d.Message != "dicc.toml está vacío y el código tiene 3 claves" {
		t.Errorf("D011-B = %+v", d)
	}

	sinClaves := valProject()
	if ds := Validate(sinClaves, vacia, t.TempDir()); len(ds) != 0 {
		t.Fatalf("vacía sin claves = %v, quería ninguno", ds)
	}
}

func TestValidateD013(t *testing.T) {
	p := valProject(
		valKey("A.B.C.X", "a.go", 1),
		valKey("A.B.D.Y", "b.go", 2),
		valKey("A.Q.C.Z", "c.go", 3),
		valKey("Z.B.C.W", "d.go", 4),
	)
	diags := Validate(p, taxCon("A.B.C"), t.TempDir())
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D013", "D013", "D013"}) {
		t.Fatalf("diagnósticos = %v, quería tres D013", got)
	}
	want := []struct {
		msg  string
		file string
		line int
	}{
		{`key "A.B.D.Y" fuera de taxonomía: concepto "D" no declarado`, "b.go", 2},
		{`key "A.Q.C.Z" fuera de taxonomía: subdominio "Q" no declarado`, "c.go", 3},
		{`key "Z.B.C.W" fuera de taxonomía: dominio "Z" no declarado`, "d.go", 4},
	}
	for i, w := range want {
		d := diags[i]
		if d.Severity != Error || d.Message != w.msg || d.File != w.file || d.Line != w.line {
			t.Errorf("D013[%d] = %+v, quería %+v", i, d, w)
		}
	}
}

func TestValidateD104(t *testing.T) {
	p := valProject(valKey("A.B.C.X", "a.go", 1))
	diags := Validate(p, taxCon("A.B.C", "A.B.D", "E.F.G"), t.TempDir())
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D104", "D104"}) {
		t.Fatalf("diagnósticos = %v, quería dos D104", got)
	}
	want := []string{
		`concepto "A.B.D" declarado sin claves`,
		`concepto "E.F.G" declarado sin claves`,
	}
	for i, w := range want {
		d := diags[i]
		if d.Severity != Warning || d.File != taxonomyFile || d.Line != 0 || d.Message != w {
			t.Errorf("D104[%d] = %+v", i, d)
		}
	}
}

func TestValidateD104ConKeyFueraDeTaxonomia(t *testing.T) {
	p := valProject(valKey("X.Y.Z.W", "a.go", 1))
	diags := Validate(p, taxCon("A.B.C"), t.TempDir())
	if got := codes(diags); !reflect.DeepEqual(got, []string{"D013", "D104"}) {
		t.Fatalf("diagnósticos = %v, quería [D013 D104]", got)
	}
	if diags[0].Message != `key "X.Y.Z.W" fuera de taxonomía: dominio "X" no declarado` {
		t.Errorf("D013 = %+v", diags[0])
	}
	if diags[1].Message != `concepto "A.B.C" declarado sin claves` {
		t.Errorf("D104 = %+v", diags[1])
	}
}

func TestValidateDeterminismo(t *testing.T) {
	p := valProject(
		valKey("A.B.D.Y", "a.go", 1),
		valKey("Z.B.C.W", "b.go", 2),
		valKey("A.B.C.X", "c.go", 3),
	)
	p.Assets = []Asset{valAsset("falta.txt", "a.go", 4)}
	tax := taxCon("A.B.C")
	primero := Validate(p, tax, t.TempDir())
	segundo := Validate(p, tax, t.TempDir())
	if !reflect.DeepEqual(diagProjection(primero), diagProjection(segundo)) {
		t.Fatalf("dos corridas difieren:\n%+v\n%+v", primero, segundo)
	}
}

func TestValidateInvariantes(t *testing.T) {
	p := valProject(valKey("Z.B.C.W", "a.go", 1))
	p.Assets = []Asset{valAsset("falta.txt", "a.go", 2)}
	diags := Validate(p, taxCon("A.B.C"), t.TempDir())
	if len(diags) == 0 {
		t.Fatal("sin diagnósticos")
	}
	for _, d := range diags {
		if d.Fix != "" {
			t.Errorf("Fix no vacío: %+v", d)
		}
		if d.Severity != Error && d.Severity != Warning {
			t.Errorf("severidad inesperada: %+v", d)
		}
	}
}

func TestValidateNilKeys(t *testing.T) {
	root := t.TempDir()

	t.Run("solo-nil", func(t *testing.T) {
		p := &ProjectModel{Keys: map[string]*Key{"X.Y.Z.W": nil}}
		diags := Validate(p, taxCon("A.B.C"), root)
		if got := codes(diags); !reflect.DeepEqual(got, []string{"D104"}) {
			t.Fatalf("diagnósticos = %v, quería [D104]", got)
		}
	})

	t.Run("nil-no-marca-usado", func(t *testing.T) {
		p := &ProjectModel{Keys: map[string]*Key{"A.B.C.X": nil}}
		diags := Validate(p, taxCon("A.B.C"), root)
		if got := codes(diags); !reflect.DeepEqual(got, []string{"D104"}) {
			t.Fatalf("diagnósticos = %v, quería [D104]", got)
		}
		if diags[0].Message != `concepto "A.B.C" declarado sin claves` {
			t.Errorf("mensaje = %q", diags[0].Message)
		}
	})

	t.Run("mezcla-d013", func(t *testing.T) {
		valida := valKey("Z.Q.R.S", "z.go", 7)
		p := &ProjectModel{Keys: map[string]*Key{
			"A.B.C.X": nil,
			"Z.Q.R.S": &valida,
		}}
		diags := Validate(p, taxCon("A.B.C"), root)
		if got := codes(diags); !reflect.DeepEqual(got, []string{"D013", "D104"}) {
			t.Fatalf("diagnósticos = %v, quería [D013 D104]", got)
		}
		if diags[0].Message != `key "Z.Q.R.S" fuera de taxonomía: dominio "Z" no declarado` || diags[0].Line != 7 {
			t.Errorf("D013 = %+v", diags[0])
		}
	})

	t.Run("empty-con-nil", func(t *testing.T) {
		vacia := &Taxonomy{Dominios: map[string]Dominio{}}
		valida := valKey("A.B.C.X", "a.go", 1)
		p := &ProjectModel{Keys: map[string]*Key{
			"A.B.C.X": &valida,
			"X.Y.Z.W": nil,
		}}
		diags := Validate(p, vacia, root)
		if got := codes(diags); !reflect.DeepEqual(got, []string{"D011"}) {
			t.Fatalf("diagnósticos = %v, quería [D011]", got)
		}
		if diags[0].Message != "dicc.toml está vacío y el código tiene 1 claves" {
			t.Errorf("mensaje = %q", diags[0].Message)
		}
	})

	t.Run("empty-solo-nil", func(t *testing.T) {
		vacia := &Taxonomy{Dominios: map[string]Dominio{}}
		p := &ProjectModel{Keys: map[string]*Key{"X.Y.Z.W": nil}}
		if diags := Validate(p, vacia, root); len(diags) != 0 {
			t.Fatalf("diagnósticos = %v, quería ninguno", diags)
		}
	})
}
