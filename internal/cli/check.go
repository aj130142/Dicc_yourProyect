package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

func runCheck(root string, noCache bool, stdout, stderr io.Writer) int {
	res, err := index.Check(root, index.Options{NoCache: noCache})
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	errores, _ := printReport(stdout, res.Diagnostics)
	if errores > 0 {
		return 1
	}
	return 0
}

var lineBreakEscaper = strings.NewReplacer(
	"\n", `\n`,
	"\r", `\r`,
)

func formatDiagnostic(d index.Diagnostic) string {
	var b strings.Builder
	if d.File != "" {
		b.WriteString(index.EscapePath(d.File))
		if d.Line > 0 {
			fmt.Fprintf(&b, ":%d", d.Line)
		}
		b.WriteString(": ")
	}
	fmt.Fprintf(&b, "%s %s: %s", d.Severity, d.Code, d.Message)
	return lineBreakEscaper.Replace(b.String())
}

func printReport(w io.Writer, ds []index.Diagnostic) (errores, warnings int) {
	for _, d := range ds {
		fmt.Fprintln(w, formatDiagnostic(d))
		for _, linea := range index.Hint(d) {
			fmt.Fprintf(w, "  %s\n", linea)
		}
		if d.Severity == index.Error {
			errores++
		} else {
			warnings++
		}
	}
	fmt.Fprintf(w, "%d errores, %d warnings\n", errores, warnings)
	return errores, warnings
}
