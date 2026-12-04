//go:build limits

package index

import (
	"math"
	"strings"
	"testing"
	"unicode/utf8"
)

// Suite B — fronteras de la gramática de key (D001/D002/D003).
func TestLimitsKeyIDFronteras(t *testing.T) {
	seg63 := strings.Repeat("a", 63)
	seg64 := strings.Repeat("a", 64)
	seg65 := strings.Repeat("a", 65)
	casos := []struct {
		name string
		key  string
		code string
	}{
		{"4 segmentos mínimos", "A.B.C.D", ""},
		{"inicial minúscula válida", "a.B.C.D", ""},
		{"5 segmentos", "A.B.C.D.E", ""},
		{"3 segmentos", "A.B.C", "D002"},
		{"1 segmento", "A", "D002"},
		{"segmento vacío", "A..C.D", "D001"},
		{"empieza con dígito", "1A.B.C.D", "D001"},
		{"empieza con guion bajo", "_A.B.C.D", "D001"},
		{"carácter inválido", "A.B.C.D!", "D001"},
		{"punto final", "A.B.C.D.", "D001"},
		{"63 caracteres", "A.B.C." + seg63, ""},
		{"64 caracteres", "A.B.C." + seg64, ""},
		{"65 caracteres", "A.B.C." + seg65, "D003"},
		{"reservado CON", "CON.B.C.D", "D001"},
		{"reservado prn minúscula", "prn.B.C.D", "D001"},
		{"reservado COM9", "A.B.C.COM9", "D001"},
		{"reservado lpt1 minúscula", "A.B.C.lpt1", "D001"},
		{"no reservado COM0", "A.B.C.COM0", ""},
		{"carácter unicode", "Á.B.C.D", "D001"},
		{"path traversal en segmento", "A.B.C.../etc", "D001"},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			dg, ok := validateKeyID(c.key)
			if c.code == "" {
				if !ok {
					t.Fatalf("key %q rechazada: %+v", c.key, dg)
				}
				return
			}
			if ok || dg.Code != c.code {
				t.Fatalf("key %q: ok=%v code=%q, quería %q", c.key, ok, dg.Code, c.code)
			}
		})
	}
}

// Suite B — desc: el umbral D102 se cuenta en runas, no en bytes.
func TestLimitsDescRunas(t *testing.T) {
	casos := []struct {
		name string
		desc string
		code string
	}{
		{"vacía", "", "D101"},
		{"9 runas", "abcdefghi", "D102"},
		{"10 runas", "abcdefghij", ""},
		{"9 emojis (36 bytes)", strings.Repeat("😀", 9), "D102"},
		{"10 emojis", strings.Repeat("😀", 10), ""},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			src := "package main\n\n//dicc:key DOM.SUB.CORE.UNO\n//dicc:desc " + c.desc + "\nfunc F() {}\n"
			fm := parseSnippet(t, src)
			encontrado := ""
			for _, d := range fm.Diagnostics {
				if d.Code == "D101" || d.Code == "D102" {
					encontrado = d.Code
				}
			}
			if encontrado != c.code {
				t.Fatalf("código = %q, quería %q (diags=%v)", encontrado, c.code, codes(fm.Diagnostics))
			}
		})
	}
}

// Suite B — D112 con longitudes exactas 199/200/201, en runas.
func TestLimitsRuta200(t *testing.T) {
	as := func(n int) string { return strings.Repeat("a", n) }
	casos := []struct {
		name string
		ruta string
		diag bool
	}{
		{"199", as(199), false},
		{"200", as(200), false},
		{"201", as(201), true},
		{"200 runas emoji", strings.Repeat("😀", 200), false},
		{"201 runas emoji", strings.Repeat("😀", 201), true},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			if utf8.RuneCountInString(c.ruta) > 200 != c.diag {
				t.Fatalf("caso mal construido: runas=%d", utf8.RuneCountInString(c.ruta))
			}
			ds := rutasLargas(map[string]string{c.ruta: "x"})
			if c.diag {
				if len(ds) != 1 || ds[0].Code != "D112" {
					t.Fatalf("diags = %v, quería un D112", ds)
				}
				return
			}
			if len(ds) != 0 {
				t.Fatalf("diags = %v, quería ninguna", ds)
			}
		})
	}
}

// Suite B — positiveInt en los extremos de la representación.
func TestLimitsPositiveIntExtremos(t *testing.T) {
	maxInt := int64(^uint(0) >> 1)
	casos := []struct {
		in   any
		want int
		ok   bool
	}{
		{int64(maxInt), int(maxInt), true},
		{int64(maxInt) + 1, 0, false},
		{int64(math.MinInt64), 0, false},
		{int64(1), 1, true},
		{int(1), 1, true},
		{nil, 0, false},
		{[]byte("1"), 0, false},
	}
	for _, c := range casos {
		got, ok := positiveInt(c.in)
		if got != c.want || ok != c.ok {
			t.Errorf("positiveInt(%v) = %d, %v; quería %d, %v", c.in, got, ok, c.want, c.ok)
		}
	}
}

// Suite B — umbrales de max_fichas/max_lineas en dicc.toml.
func TestLimitsTaxonomyUmbrales(t *testing.T) {
	base := "[A]\n[A.B]\n[A.B.C]\ndesc=\"c\"\n"
	casos := []struct {
		name  string
		extra string
		diag  bool
	}{
		{"max_fichas 1", "max_fichas=1\n", false},
		{"max_lineas 1", "max_lineas=1\n", false},
		{"max_fichas 0", "max_fichas=0\n", true},
		{"max_lineas 0", "max_lineas=0\n", true},
		{"max_fichas negativo", "max_fichas=-5\n", true},
		{"max_fichas float", "max_fichas=1.5\n", true},
		{"max_fichas string", "max_fichas=\"10\"\n", true},
		{"max_lineas negativo", "max_lineas=-5\n", true},
		{"max_lineas float", "max_lineas=1.5\n", true},
		{"max_lineas string", "max_lineas=\"10\"\n", true},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			_, diags := loadToml(t, base+c.extra)
			tieneD012 := false
			for _, d := range diags {
				if d.Code == "D012" {
					tieneD012 = true
				}
			}
			if tieneD012 != c.diag {
				t.Fatalf("D012 = %v, quería %v (diags=%v)", tieneD012, c.diag, diags)
			}
		})
	}
}
