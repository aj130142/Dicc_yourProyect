package cli

import (
	"fmt"
	"io"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

func runFind(root, texto, format string, limit int, stdout, stderr io.Writer) int {
	load, code := loadForQuery(root, stderr)
	if load == nil {
		return code
	}
	keys := index.FindKeys(load.Project, texto)
	if total := len(keys); limit > 0 && total > limit {
		keys = keys[:limit]
		fmt.Fprintf(stderr, "mostrando %d de %d coincidencias\n", limit, total)
	}
	out, err := index.FormatFind(keys, format)
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	_, _ = io.WriteString(stdout, out)
	return 0
}
