package cli

import (
	"fmt"
	"io"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

func runPath(root, key string, stdout, stderr io.Writer) int {
	load, code := loadForQuery(root, stderr)
	if load == nil {
		return code
	}
	k := load.Project.Keys[key]
	if k == nil {
		fmt.Fprintf(stderr, "key %q no encontrada\n", key)
		return 1
	}
	_, _ = io.WriteString(stdout, index.FormatPath(k))
	return 0
}
