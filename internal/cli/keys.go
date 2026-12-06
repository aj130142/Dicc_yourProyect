package cli

import (
	"fmt"
	"io"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

func runKeys(root string, tree bool, format string, stdout, stderr io.Writer) int {
	load, code := loadForQuery(root, stderr)
	if load == nil {
		return code
	}
	keys := index.SortedKeys(load.Project)
	if len(keys) == 0 {
		fmt.Fprintln(stderr, "no se encontraron claves //dicc:key")
		return 0
	}

	var out string
	var err error
	switch {
	case tree:
		out = index.FormatKeysTree(keys)
	case format == "json":
		out, err = index.FormatKeysJSON(keys)
	default:
		out = index.FormatKeysPlain(keys)
	}
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	_, _ = io.WriteString(stdout, out)
	return 0
}
