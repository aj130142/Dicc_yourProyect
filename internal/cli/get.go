package cli

import (
	"fmt"
	"io"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

func runGet(root, key, format string, stdout, stderr io.Writer) int {
	load, code := loadForQuery(root, stderr)
	if load == nil {
		return code
	}
	k := load.Project.Keys[key]
	if k == nil {
		fmt.Fprintf(stderr, "key %q no encontrada\n", key)
		return 1
	}
	out, err := index.FormatGet(k, index.VarsForKey(load.Project, key), format)
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	_, _ = io.WriteString(stdout, out)
	return 0
}
