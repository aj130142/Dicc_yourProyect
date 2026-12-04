//go:build limits

package index

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Suite B — dicc.toml corrupto, truncado, binario o con estructura inválida:
// siempre D012, nunca panic.
func TestLimitsTomlHostil(t *testing.T) {
	casos := []struct {
		name string
		data string
	}{
		{"binario", "\xff\xfe\x00\x01\x02"},
		{"truncado", "[DOM"},
		{"valor truncado", "[DOM]\ndesc = "},
		{"raíz no tabla", "A = 1"},
		{"tabla reservada", "[desc]\ndesc=\"x\""},
		{"desc no string", "[A]\ndesc = 1"},
		{"campo desconocido en dominio", "[A]\ndesc=\"a\"\nextra=\"x\""},
		{"campo desconocido en concepto", "[A]\ndesc=\"a\"\n[A.B]\ndesc=\"b\"\n[A.B.C]\ndesc=\"c\"\nzzz=\"x\""},
		{"cuarto nivel", "[A]\ndesc=\"a\"\n[A.B]\ndesc=\"b\"\n[A.B.C]\ndesc=\"c\"\n[A.B.C.D]\ndesc=\"d\""},
		{"desc duplicada", "[A]\ndesc=\"a\"\ndesc=\"b\""},
		{"nombre inválido", "[1A]\ndesc=\"a\""},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, taxonomyFile), []byte(c.data), 0o644); err != nil {
				t.Fatal(err)
			}
			_, diags, err := LoadTaxonomy(dir)
			if err != nil {
				t.Fatalf("LoadTaxonomy devolvió error de I/O: %v", err)
			}
			tieneD012 := false
			for _, d := range diags {
				if d.Code == "D012" {
					tieneD012 = true
					if strings.Contains(d.Message, "\n") && !strings.Contains(d.Message, "\\n") {
						t.Errorf("mensaje multilínea sin escape: %q", d.Message)
					}
				}
			}
			if !tieneD012 {
				t.Fatalf("sin D012 para %q (diags=%v)", c.data, diags)
			}
		})
	}
}

// Suite B — archivos Go corruptos: D018 con línea y sin panic.
func TestLimitsGoNoParseable(t *testing.T) {
	casos := []struct {
		name string
		src  string
	}{
		{"vacío", ""},
		{"solo package", "package"},
		{"llave sin cerrar", "package main\nfunc {\n"},
		{"string sin cerrar", "package main\nvar s = \"sin cerrar\n"},
		{"binario", "\xff\xfe\x00package main\n"},
		{"comentario sin cerrar", "package main\n/* sin cerrar\n"},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			fm := parseSnippet(t, c.src)
			encontrado := false
			for _, d := range fm.Diagnostics {
				if d.Code == "D018" {
					encontrado = true
					if d.Line <= 0 {
						t.Errorf("D018 sin línea: %+v", d)
					}
					if c.name == "llave sin cerrar" && d.Line != 2 {
						t.Errorf("D018 línea = %d, quería 2", d.Line)
					}
				}
			}
			if !encontrado {
				t.Fatalf("sin D018 (diags=%v)", codes(fm.Diagnostics))
			}
		})
	}
}

// Suite B — directivas con entradas hostiles: keys inyectadas, assets con
// traversal, deps auto-referenciadas y control chars en texto.
func TestLimitsDirectivasHostiles(t *testing.T) {
	src := `package main

//dicc:key A.B.C.D; rm -rf /
//dicc:desc Descripción con intento de inyección
func INY() {}

//dicc:key DOM.SUB.CORE.UNO
//dicc:desc Descripción con emoji 😀 y RTL ‮ y control ` + "\x01" + ` y tab` + "\t" + `fin
//dicc:asset ../../etc/passwd
//dicc:deps DOM.SUB.CORE.UNO
func UNO() {}

//dicc:key DOM.SUB.CORE.DOS
//dicc:desc Descripción del asset absoluto
//dicc:asset /etc/passwd
func DOS() {}
`
	fm := parseSnippet(t, src)

	for _, k := range fm.Keys {
		if strings.Contains(k.ID, ";") || strings.Contains(k.ID, "..") {
			t.Fatalf("key inyectada aceptada: %q", k.ID)
		}
	}
	for _, d := range fm.Diagnostics {
		if d.Code == "D004" || d.Code == "D001" {
			// esperados para la key malformada
			continue
		}
		if strings.Contains(d.Message, "\n") && !strings.Contains(d.Message, "\\n") {
			t.Errorf("mensaje con newline sin escapar: %q", d.Message)
		}
	}

	uno := keyByID(t, fm, "DOM.SUB.CORE.UNO")
	if !strings.Contains(uno.Desc, "😀") || !strings.Contains(uno.Desc, "\x01") {
		t.Fatalf("desc hostil alterada: %q", uno.Desc)
	}
	if len(uno.Assets) != 1 || uno.Assets[0] != "../../etc/passwd" {
		t.Fatalf("asset traversal = %v", uno.Assets)
	}
	dos := keyByID(t, fm, "DOM.SUB.CORE.DOS")
	if len(dos.Assets) != 1 || dos.Assets[0] != "/etc/passwd" {
		t.Fatalf("asset absoluto = %v", dos.Assets)
	}

	// D010: ningún asset puede existir fuera de la raíz.
	var assets []Asset
	for _, k := range fm.Keys {
		for _, a := range k.Assets {
			assets = append(assets, Asset{Path: a, Origin: Origin{File: "a.go", Line: 1}})
		}
	}
	ds := Validate(&ProjectModel{Assets: assets}, nil, t.TempDir())
	d010 := 0
	for _, d := range ds {
		if d.Code == "D010" {
			d010++
		}
	}
	if d010 != 2 {
		t.Fatalf("D010 = %d, quería 2 (diags=%v)", d010, ds)
	}
	d105 := 0
	for _, d := range fm.Diagnostics {
		if d.Code == "D105" {
			d105++
		}
	}
	if d105 != 2 {
		t.Fatalf("D105 = %d, quería 2 (diags=%v)", d105, fm.Diagnostics)
	}
}

func keyByID(t *testing.T, fm *FileModel, id string) Key {
	t.Helper()
	for _, k := range fm.Keys {
		if k.ID == id {
			return k
		}
	}
	t.Fatalf("key %q ausente (keys=%v)", id, fm.Keys)
	return Key{}
}

// Suite B — dependencia de una key consigo misma: D106 controlado.
func TestLimitsDependenciaAutoReferente(t *testing.T) {
	files := map[string]*FileModel{
		"a.go": {Keys: []Key{{
			ID:     "DOM.SUB.CORE.UNO",
			Desc:   "Descripción suficientemente larga",
			Deps:   []string{"DOM.SUB.CORE.UNO"},
			Origin: Origin{File: "a.go", Line: 3},
		}}},
	}
	_, diags := Aggregate(files)
	tiene := false
	for _, d := range diags {
		if d.Code == "D106" {
			tiene = true
		}
	}
	if !tiene {
		t.Fatalf("sin D106 para auto-referencia (diags=%v)", diags)
	}
}

// Suite B — CRLF/LF mezclados: una sola línea por registro y línea física
// correcta.
func TestLimitsCRLFMixto(t *testing.T) {
	src := "package main\r\n\r\n//dicc:key DOM.SUB.CORE.UNO\r\n//dicc:desc Descripción con CRLF\r\nfunc UNO() {}\n"
	fm := parseSnippet(t, src)
	for _, d := range fm.Diagnostics {
		if d.Code == "D018" {
			t.Fatalf("D018 con CRLF: %+v", d)
		}
	}
	k := keyByID(t, fm, "DOM.SUB.CORE.UNO")
	if k.Origin.Line != 5 {
		t.Fatalf("línea = %d, quería 5", k.Origin.Line)
	}
	out, err := FormatLS([]*Key{&k}, "plain")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(out, "\n") != 1 || strings.ContainsRune(out, '\r') {
		t.Fatalf("salida no es una línea limpia: %q", out)
	}
	if strings.ContainsRune(k.Desc, '\r') {
		t.Fatalf("desc conserva CR: %q", k.Desc)
	}
}

// Suite B — Unicode/emoji/RTL/control en desc no rompen el contrato de una
// línea por registro.
func TestLimitsUnicodeDescUnaLinea(t *testing.T) {
	desc := "😀‮abc\x01\tfin"
	k := &Key{ID: "DOM.SUB.CORE.UNO", Desc: desc, Origin: Origin{File: "a.go", Line: 1}}
	out, err := FormatLS([]*Key{k}, "plain")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(out, "\n") != 1 {
		t.Fatalf("más de una línea: %q", out)
	}
	if !strings.Contains(out, `\t`) {
		t.Fatalf("tab no escapado: %q", out)
	}
	toon, err := FormatLS([]*Key{k}, "toon")
	if err != nil || strings.Count(toon, "\n") != 2 {
		t.Fatalf("TOON roto: %q %v", toon, err)
	}
}
