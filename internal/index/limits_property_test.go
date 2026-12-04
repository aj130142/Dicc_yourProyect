//go:build limits

package index

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const propSeed = int64(0xD1CC5EED)

func randomSegment(r *rand.Rand) string {
	n := 1 + r.Intn(64)
	b := make([]byte, n)
	const first = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	b[0] = first[r.Intn(len(first))]
	const chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_-"
	for i := 1; i < n; i++ {
		b[i] = chars[r.Intn(len(chars))]
	}
	s := string(b)
	if segmentosReservados[strings.ToUpper(s)] {
		s = "X" + s
	}
	return s
}

// Suite B — propiedad: toda key generada por la gramática es válida y ningún
// segmento escapa la ruta; toda mutación con carácter prohibido es inválida.
func TestLimitsPropertyKeyGrammar(t *testing.T) {
	r := rand.New(rand.NewSource(propSeed))
	for i := 0; i < 2000; i++ {
		segs := make([]string, 4+r.Intn(5))
		for j := range segs {
			segs[j] = randomSegment(r)
		}
		key := strings.Join(segs, ".")
		if dg, ok := validateKeyID(key); !ok {
			t.Fatalf("seed=%d iter=%d: key generada %q rechazada: %+v", propSeed, i, key, dg)
		}
		for _, s := range segs {
			if s == "" || strings.ContainsAny(s, `/\`) || strings.Contains(s, "..") {
				t.Fatalf("seed=%d iter=%d: segmento inseguro %q", propSeed, i, s)
			}
		}

		malo := key
		switch r.Intn(4) {
		case 0:
			pos := r.Intn(len(key) + 1)
			inv := "+!$/\\@ "[r.Intn(7)]
			malo = malo[:pos] + string(inv) + malo[pos:]
		case 1:
			pos := strings.Index(key, ".")
			malo = key[:pos] + key[pos+1:]
			if len(strings.Split(malo, ".")) >= 4 {
				malo += ".CON"
			}
		case 2:
			pos := strings.Index(key, ".")
			malo = key[:pos] + "." + key[pos:]
		default:
			malo = "1" + key
		}
		if _, ok := validateKeyID(malo); ok {
			t.Fatalf("seed=%d iter=%d: mutación %q aceptada", propSeed, i, malo)
		}
	}
}

// Suite B — propiedad: el parser nunca pánica con bytes arbitrarios.
func TestLimitsPropertyParserNoPanic(t *testing.T) {
	const parserSeed = propSeed ^ 0xBAD
	r := rand.New(rand.NewSource(parserSeed))
	dir := t.TempDir()
	for i := 0; i < 200; i++ {
		data := make([]byte, r.Intn(4096))
		if _, err := r.Read(data); err != nil {
			t.Fatal(err)
		}
		abs := filepath.Join(dir, fmt.Sprintf("f%03d.go", i))
		if err := os.WriteFile(abs, data, 0o644); err != nil {
			t.Fatal(err)
		}
		fm, err := ParseFile(abs, "f.go")
		if err != nil {
			t.Fatalf("seed=%d iter=%d: error de I/O leyendo archivo propio: %v", parserSeed, i, err)
		}
		if fm == nil {
			t.Fatalf("seed=%d iter=%d: FileModel nil", parserSeed, i)
		}
	}
}

// Suite B — propiedad: Aggregate es determinista ante el orden de archivos.
func TestLimitsPropertyAggregateDeterminista(t *testing.T) {
	files := map[string]*FileModel{
		"b.go": {Keys: []Key{
			{ID: "A.B.C.X", Desc: "x", Deps: []string{"A.B.C.Y"}, Origin: Origin{File: "b.go", Line: 4}},
			{ID: "A.B.C.Z", Desc: "z", Origin: Origin{File: "b.go", Line: 9}},
		}},
		"a.go": {Keys: []Key{
			{ID: "A.B.C.Y", Desc: "y", Deps: []string{"A.B.C.X", "A.B.C.NO"}, Origin: Origin{File: "a.go", Line: 5}},
			{ID: "A.B.C.X", Desc: "dup", Origin: Origin{File: "a.go", Line: 2}},
		}},
	}
	_, d1 := Aggregate(files)
	_, d2 := Aggregate(files)
	if len(d1) != len(d2) {
		t.Fatalf("determinismo: %d vs %d", len(d1), len(d2))
	}
	for i := range d1 {
		if d1[i] != d2[i] {
			t.Fatalf("diag %d difiere: %+v vs %+v", i, d1[i], d2[i])
		}
	}
	if len(d1) == 0 {
		t.Fatal("el caso debería producir diagnósticos")
	}
}

func FuzzValidateKeyID(f *testing.F) {
	f.Add("A.B.C.D")
	f.Add("A..C.D")
	f.Add("CON.B.C.D")
	f.Add(strings.Repeat("a", 65) + ".B.C.D")
	f.Add("A.B.C.D.")
	f.Fuzz(func(t *testing.T, key string) {
		dg, ok := validateKeyID(key)
		if !ok && dg.Code == "" {
			t.Fatalf("key %q rechazada sin código", key)
		}
		if ok && len(strings.Split(key, ".")) < 4 {
			t.Fatalf("key %q aceptada con menos de 4 segmentos", key)
		}
		if ok && strings.ContainsAny(key, `/\`) {
			t.Fatalf("key %q aceptada con separador de ruta", key)
		}
	})
}

func FuzzSplitVarArgs(f *testing.F) {
	f.Add("")
	f.Add("v desc")
	f.Add("A.B.C.D v desc")
	f.Add("A.B.C.D")
	f.Fuzz(func(t *testing.T, args string) {
		id, _, _, explicit := splitVarArgs(args)
		if explicit && !strings.Contains(id, ".") {
			t.Fatalf("explicit sin punto: id=%q", id)
		}
		if !explicit && id != "" {
			t.Fatalf("no explicit con id=%q", id)
		}
	})
}

func FuzzSplitEmbedPatterns(f *testing.F) {
	f.Add("")
	f.Add("assets/x.txt")
	f.Add(`"a b.txt" all:dir/*.txt`)
	f.Add("`\"sin cerrar")
	f.Fuzz(func(t *testing.T, args string) {
		_ = splitEmbedPatterns(args)
	})
}

func FuzzParseFile(f *testing.F) {
	f.Add("package main\n\n//dicc:key A.B.C.D\n//dicc:desc Descripción suficiente\nfunc D() {}\n")
	f.Add("package main\nfunc {")
	f.Add("")
	f.Fuzz(func(t *testing.T, src string) {
		dir := t.TempDir()
		abs := filepath.Join(dir, "x.go")
		if err := os.WriteFile(abs, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		fm, err := ParseFile(abs, "x.go")
		if err != nil {
			t.Fatalf("error de I/O inesperado: %v", err)
		}
		if fm == nil {
			t.Fatal("FileModel nil")
		}
	})
}
