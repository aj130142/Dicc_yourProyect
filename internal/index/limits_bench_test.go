//go:build limits

package index

import (
	"os"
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
	root := syntheticRoot(b, 100, 10) // 1000 claves
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Check(root, Options{NoCache: true}); err != nil {
			b.Fatal(err)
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
