package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const skeleton = `# dicc.toml — vocabulario válido del proyecto.
# Toda key //dicc:key debe pertenecer a un concepto declarado aquí.
#
# Estructura de tres niveles: dominio → subdominio → concepto.
#
# Ejemplo:
#
#   [CLI]
#   desc = "Interfaz de línea de comandos"
#
#   [CLI.menu]
#   desc = "Pantallas de menú"
#
#   [CLI.menu.hubBattle]
#   desc = "Menú principal de batalla"
#
# Opcionales por concepto:
#   archivo    = "nombre-sin-extension"
#   max_fichas = 50
#   max_lineas = 800
`

func runInit(root string, stdout, stderr io.Writer) int {
	path := filepath.Join(root, "dicc.toml")

	if _, err := os.Lstat(path); err == nil {
		fmt.Fprintf(stdout, "dicc.toml ya existe en %s, no se modificó\n", path)
		return 0
	} else if !os.IsNotExist(err) {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}

	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		if os.IsExist(err) {
			fmt.Fprintf(stdout, "dicc.toml ya existe en %s, no se modificó\n", path)
			return 0
		}
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	if _, err := f.WriteString(skeleton); err != nil {
		f.Close()
		os.Remove(path)
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}

	fmt.Fprintf(stdout, "dicc.toml creado en %s\n", path)
	return 0
}
