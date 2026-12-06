package index

import (
	"sort"
	"strings"
)

// Severity ordena los diagnósticos: los errores van primero.
type Severity int

const (
	Error Severity = iota
	Warning
)

func (s Severity) String() string {
	if s == Warning {
		return "warning"
	}
	return "error"
}

// Diagnostic es el reporte de una regla violada. Fix queda reservado y vacío en v1.
type Diagnostic struct {
	Code     string   `json:"code"`
	Severity Severity `json:"severity"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Message  string   `json:"message"`
	Fix      string   `json:"fix,omitempty"`
}

func HasErrors(ds []Diagnostic) bool {
	for _, d := range ds {
		if d.Severity == Error {
			return true
		}
	}
	return false
}

func SortDiagnostics(ds []Diagnostic) {
	sort.SliceStable(ds, func(i, j int) bool {
		a, b := ds[i], ds[j]
		if a.Severity != b.Severity {
			return a.Severity < b.Severity
		}
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		if a.File != b.File {
			return a.File < b.File
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Message < b.Message
	})
}

// Hint devuelve las pistas de D011 sin indentar; la CLI las imprime con dos espacios.
func Hint(d Diagnostic) []string {
	if d.Code != "D011" {
		return nil
	}
	if strings.HasPrefix(d.Message, "dicc.toml no encontrado") {
		return []string{
			"Pasos:",
			"1. dicc init",
			"2. dicc keys --tree",
			"3. completar dicc.toml con esas claves y su desc",
			"4. dicc check",
			"5. dicc index",
		}
	}
	return []string{"Corré dicc keys --tree para verlas y completá dicc.toml."}
}
