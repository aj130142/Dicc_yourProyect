package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

func runIndex(root string, noCache bool, stdout, stderr io.Writer) int {
	res, err := index.Check(root, index.Options{NoCache: noCache})
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	errores, _ := printReport(stdout, res.Diagnostics)
	if errores > 0 {
		return 1
	}
	escritos, sinCambios, err := writeGenerated(root, res.Generated)
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	fmt.Fprintf(stdout, "dicc/: %d escritos, %d sin cambios\n", escritos, sinCambios)
	return 0
}

func writeGenerated(root string, generated map[string]string) (escritos, sinCambios int, err error) {
	rutas := make([]string, 0, len(generated))
	for ruta := range generated {
		rutas = append(rutas, ruta)
	}
	sort.Strings(rutas)

	for _, rel := range rutas {
		full := joinRoot(root, rel)
		anterior, errRead := os.ReadFile(full)
		if errRead == nil {
			if bytes.Equal(anterior, []byte(generated[rel])) {
				sinCambios++
				continue
			}
		} else if !os.IsNotExist(errRead) {
			return escritos, sinCambios, errRead
		}

		dir := filepath.Dir(full)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return escritos, sinCambios, err
		}
		tmp, err := os.CreateTemp(dir, ".dicc-tmp-*")
		if err != nil {
			return escritos, sinCambios, err
		}
		tmpName := tmp.Name()
		limpiar := func() {
			tmp.Close()
			os.Remove(tmpName)
		}
		if err := tmp.Chmod(0o644); err != nil {
			limpiar()
			return escritos, sinCambios, err
		}
		if _, err := tmp.WriteString(generated[rel]); err != nil {
			limpiar()
			return escritos, sinCambios, err
		}
		if err := tmp.Close(); err != nil {
			os.Remove(tmpName)
			return escritos, sinCambios, err
		}
		if err := os.Rename(tmpName, full); err != nil {
			os.Remove(tmpName)
			return escritos, sinCambios, err
		}
		escritos++
	}
	return escritos, sinCambios, nil
}
