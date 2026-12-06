//go:build limits

package index

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func benchBudget(b *testing.B) time.Duration {
	ms := 3000
	if v := os.Getenv("DICC_BENCH_BUDGET_MS"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			b.Fatalf("DICC_BENCH_BUDGET_MS inválido: %q", v)
		}
		ms = n
	}
	return time.Duration(ms) * time.Millisecond
}

func checkBudget(b *testing.B) {
	if b.N == 0 {
		return
	}
	avg := b.Elapsed() / time.Duration(b.N)
	if avg > benchBudget(b) {
		b.Fatalf("presupuesto excedido: %v por op > %v (ajustar DICC_BENCH_BUDGET_MS)", avg, benchBudget(b))
	}
}

// Suite B — benchmark del pipeline completo (lectura+parseo+validación) con
// presupuesto configurable por DICC_BENCH_BUDGET_MS (default 3000 ms).
func BenchmarkCheck(b *testing.B) {
	casos := []struct {
		nombre   string
		archivos int
		claves   int
	}{
		{"1k", 100, 10},
		{"10k", 1000, 10},
	}
	if os.Getenv("DICC_BENCH_VOLUME") == "100k" {
		casos = append(casos, struct {
			nombre   string
			archivos int
			claves   int
		}{"100k", 10000, 10})
	}
	for _, c := range casos {
		b.Run(c.nombre, func(b *testing.B) {
			root := syntheticRoot(b, c.archivos, c.claves)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if _, err := Check(root, Options{NoCache: true}); err != nil {
					b.Fatal(err)
				}
			}
			b.StopTimer()
			checkBudget(b)
		})
	}
}

// Suite B — costo aislado de leer/unmarshalear model.json.
func BenchmarkLoadCache(b *testing.B) {
	root := syntheticRoot(b, 100, 10)
	if _, err := Check(root, Options{}); err != nil {
		b.Fatal(err)
	}
	if fi, err := os.Stat(filepath.Join(root, cacheDir, cacheFile)); err == nil {
		b.Logf("model.json: %d bytes", fi.Size())
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, ds := LoadCache(root); len(ds) != 0 {
			b.Fatalf("diagnósticos inesperados: %v", ds)
		}
	}
	b.StopTimer()
	checkBudget(b)
}

// Suite B — cache fresca: el atajo de stat evita leer y parsear.
func BenchmarkCheckCache(b *testing.B) {
	root := syntheticRoot(b, 100, 10)
	if _, err := Check(root, Options{}); err != nil {
		b.Fatal(err)
	}
	// Envejecer los .go y refrescar la cache para que el atajo de stat aplique
	// desde la primera iteración medida.
	viejos := time.Now().Add(-time.Hour)
	err := filepath.WalkDir(filepath.Join(root, "src"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		return os.Chtimes(p, viejos, viejos)
	})
	if err != nil {
		b.Fatal(err)
	}
	if _, err := Check(root, Options{}); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Check(root, Options{}); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
	checkBudget(b)
}

// Suite B — costo de Project cuando max_fichas obliga a partir el concepto.
func BenchmarkProjectParticion(b *testing.B) {
	tax := &Taxonomy{Dominios: map[string]Dominio{
		"VOL": {Subdominios: map[string]Subdominio{
			"SYN": {Conceptos: map[string]Concepto{
				"CONC": {MaxFichas: 100, MaxLineas: 10000000},
			}},
		}},
	}}
	p := &ProjectModel{Keys: map[string]*Key{}}
	for i := 0; i < 20000; i++ {
		id := fmt.Sprintf("VOL.SYN.CONC.G%03d.K%05d", i%200, i)
		p.Keys[id] = &Key{ID: id, Desc: "Descripción sintética del concepto", Origin: Origin{File: "src/x.go", Line: i + 1}}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, diags := Project(p, tax); len(diags) != 0 {
			b.Fatalf("diagnósticos inesperados: %v", diags)
		}
	}
	b.StopTimer()
	checkBudget(b)
}

// Suite B — benchmark de búsqueda sobre 1000 claves ya cargadas.
func BenchmarkFind(b *testing.B) {
	root := syntheticRoot(b, 100, 10)
	res, err := Load(root, Options{NoCache: true})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if got := FindKeys(res.Project, "k05"); len(got) == 0 {
			b.Fatal("sin coincidencias")
		}
	}
	b.StopTimer()
	checkBudget(b)
}

// Suite B — benchmark de agregado sobre el modelo ya cargado.
func BenchmarkAggregate(b *testing.B) {
	root := syntheticRoot(b, 100, 10)
	res, err := Load(root, Options{NoCache: true})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, diags := Aggregate(res.Project.Files); len(diags) > 0 {
			b.Fatalf("diagnósticos inesperados: %v", diags)
		}
	}
	b.StopTimer()
	checkBudget(b)
}
