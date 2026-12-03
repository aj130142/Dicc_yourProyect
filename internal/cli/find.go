package cli

import (
	"fmt"
	"io"

	"dicc/internal/index"
)

func runFind(root, texto, format string, stdout, stderr io.Writer) int {
	load, code := loadForQuery(root, stderr)
	if load == nil {
		return code
	}
	out, err := index.FormatFind(index.FindKeys(load.Project, texto), format)
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	_, _ = io.WriteString(stdout, out)
	return 0
}
