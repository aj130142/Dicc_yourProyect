package cli

import (
	"fmt"
	"io"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

func runLs(root, format string, stdout, stderr io.Writer) int {
	load, code := loadForQuery(root, stderr)
	if load == nil {
		return code
	}
	out, err := index.FormatLS(index.SortedKeys(load.Project), format)
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	_, _ = io.WriteString(stdout, out)
	return 0
}
