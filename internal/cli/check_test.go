package cli

import (
	"strings"
	"testing"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

func TestFormatDiagnosticEscapaControlesEnLinea(t *testing.T) {
	casos := []struct {
		nombre string
		d      index.Diagnostic
		want   string
	}{
		{
			nombre: "file_crlf",
			d: index.Diagnostic{
				File: "src/a\r\nb.go", Line: 5, Severity: index.Error, Code: "D008",
				Message: `key "X" sin dicc:desc`,
			},
			want: `src/a\r\nb.go:5: error D008: key "X" sin dicc:desc`,
		},
		{
			nombre: "file_lf",
			d: index.Diagnostic{
				File: "src/a\nb.go", Line: 5, Severity: index.Error, Code: "D008",
				Message: `key "X" sin dicc:desc`,
			},
			want: `src/a\nb.go:5: error D008: key "X" sin dicc:desc`,
		},
		{
			nombre: "file_cr",
			d: index.Diagnostic{
				File: "src/a\rb.go", Line: 5, Severity: index.Error, Code: "D008",
				Message: `key "X" sin dicc:desc`,
			},
			want: `src/a\rb.go:5: error D008: key "X" sin dicc:desc`,
		},
		{
			nombre: "mensaje_crlf",
			d: index.Diagnostic{
				File: "src/z.go", Line: 5, Severity: index.Error, Code: "D007",
				Message: `key "X" duplicada (ya declarada en src/a\r\nb.go:5)`,
			},
			want: `src/z.go:5: error D007: key "X" duplicada (ya declarada en src/a\r\nb.go:5)`,
		},
		{
			nombre: "mensaje_lf",
			d: index.Diagnostic{
				File: "src/z.go", Line: 5, Severity: index.Error, Code: "D007",
				Message: `key "X" duplicada (ya declarada en src/a\nb.go:5)`,
			},
			want: `src/z.go:5: error D007: key "X" duplicada (ya declarada en src/a\nb.go:5)`,
		},
		{
			nombre: "mensaje_cr",
			d: index.Diagnostic{
				File: "src/z.go", Line: 5, Severity: index.Error, Code: "D007",
				Message: `key "X" duplicada (ya declarada en src/a\rb.go:5)`,
			},
			want: `src/z.go:5: error D007: key "X" duplicada (ya declarada en src/a\rb.go:5)`,
		},
		{
			nombre: "sin_file",
			d: index.Diagnostic{
				Severity: index.Error, Code: "D001",
				Message: `segmento inválido "1"`,
			},
			want: `error D001: segmento inválido "1"`,
		},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			got := formatDiagnostic(c.d)
			if got != c.want {
				t.Fatalf("formatDiagnostic = %q, quería %q", got, c.want)
			}
			if strings.ContainsAny(got, "\n\r") {
				t.Fatalf("formatDiagnostic tiene saltos crudos: %q", got)
			}
		})
	}
}
