package index

import (
	"fmt"
	"reflect"
	"testing"
)

func diagKey(d Diagnostic) string {
	return fmt.Sprintf("%s/%s/%s/%d/%s", d.Severity, d.Code, d.File, d.Line, d.Message)
}

func TestSortDiagnostics(t *testing.T) {
	in := []Diagnostic{
		{Code: "D101", Severity: Warning, File: "b.go", Line: 1, Message: "w"},
		{Code: "D001", Severity: Error, File: "b.go", Line: 5, Message: "z"},
		{Code: "D001", Severity: Error, File: "a.go", Line: 9, Message: "y"},
		{Code: "D001", Severity: Error, File: "a.go", Line: 2, Message: "x"},
		{Code: "D002", Severity: Error, File: "a.go", Line: 1, Message: "q"},
		{Code: "D001", Severity: Error, File: "a.go", Line: 2, Message: "w"},
	}
	want := []string{
		"error/D001/a.go/2/w",
		"error/D001/a.go/2/x",
		"error/D001/a.go/9/y",
		"error/D001/b.go/5/z",
		"error/D002/a.go/1/q",
		"warning/D101/b.go/1/w",
	}
	SortDiagnostics(in)
	got := make([]string, len(in))
	for i, d := range in {
		got[i] = diagKey(d)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("orden = %v, quería %v", got, want)
	}
}

func TestHasErrors(t *testing.T) {
	casos := []struct {
		name string
		in   []Diagnostic
		want bool
	}{
		{"nil", nil, false},
		{"vacío", []Diagnostic{}, false},
		{"solo warnings", []Diagnostic{{Code: "D101", Severity: Warning}}, false},
		{"un error", []Diagnostic{{Code: "D001", Severity: Error}}, true},
		{"mixto", []Diagnostic{{Severity: Warning}, {Severity: Error}}, true},
	}
	for _, c := range casos {
		if got := HasErrors(c.in); got != c.want {
			t.Errorf("%s: HasErrors = %v, quería %v", c.name, got, c.want)
		}
	}
}

func TestHint(t *testing.T) {
	a := Hint(Diagnostic{Code: "D011", Severity: Error, Message: "dicc.toml no encontrado"})
	wantA := []string{
		"Pasos:",
		"1. dicc init",
		"2. dicc keys --tree",
		"3. completar dicc.toml con esas claves y su desc",
		"4. dicc check",
		"5. dicc index",
	}
	if !reflect.DeepEqual(a, wantA) {
		t.Errorf("Hint D011-A = %v, quería %v", a, wantA)
	}

	b := Hint(Diagnostic{Code: "D011", Severity: Error, Message: `dicc.toml está vacío y el código tiene 3 claves`})
	wantB := []string{"Corré dicc keys --tree para verlas y completá dicc.toml."}
	if !reflect.DeepEqual(b, wantB) {
		t.Errorf("Hint D011-B = %v, quería %v", b, wantB)
	}

	if got := Hint(Diagnostic{Code: "D001"}); got != nil {
		t.Errorf("Hint D001 = %v, quería nil", got)
	}
}

func TestSeverityString(t *testing.T) {
	if Error.String() != "error" || Warning.String() != "warning" {
		t.Fatalf("Severity.String inesperado: %q %q", Error, Warning)
	}
}
