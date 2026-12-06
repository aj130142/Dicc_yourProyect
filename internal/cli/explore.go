package cli

import (
	"fmt"
	"io"

	"github.com/aj130142/Dicc_yourProyect/internal/explore"
)

func runExplore(root string, port int, stdout, stderr io.Writer) int {
	if err := explore.Serve(root, port, stdout); err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	return 0
}
