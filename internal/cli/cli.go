package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type options struct {
	root    string
	noCache bool
}

// Run ejecuta la CLI y devuelve el exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}

	command := args[0]
	switch command {
	case "init", "check", "index":
	default:
		fmt.Fprintf(stderr, "dicc: comando desconocido %q\n", command)
		usage(stderr)
		return 2
	}

	opts, positionals, err := parseFlags(command, args[1:])
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		usage(stderr)
		return 2
	}
	if len(positionals) > 0 {
		fmt.Fprintf(stderr, "dicc: argumento inesperado %q\n", positionals[0])
		usage(stderr)
		return 2
	}
	clean, err := normalizeRoot(opts.root)
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	opts.root = clean

	switch command {
	case "init":
		return runInit(opts.root, stdout, stderr)
	case "check":
		return runCheck(opts.root, opts.noCache, stdout, stderr)
	default:
		return runIndex(opts.root, opts.noCache, stdout, stderr)
	}
}

func parseFlags(command string, args []string) (options, []string, error) {
	opts := options{root: "."}
	var positionals []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--root":
			if i+1 >= len(args) {
				return opts, positionals, fmt.Errorf("flag --root requiere valor")
			}
			i++
			opts.root = args[i]
		case strings.HasPrefix(arg, "--root="):
			opts.root = strings.TrimPrefix(arg, "--root=")
		case arg == "--no-cache":
			if command != "check" && command != "index" {
				return opts, positionals, fmt.Errorf("flag --no-cache no válido para %s", command)
			}
			opts.noCache = true
		case strings.HasPrefix(arg, "-"):
			return opts, positionals, fmt.Errorf("flag desconocido %q", arg)
		default:
			positionals = append(positionals, arg)
		}
	}
	return opts, positionals, nil
}

func normalizeRoot(root string) (string, error) {
	if root == "" {
		return "", fmt.Errorf("root inválido: ruta vacía")
	}
	for _, part := range strings.Split(filepath.ToSlash(root), "/") {
		if part == ".." {
			return "", fmt.Errorf("root inválido: no puede contener '..': %s", root)
		}
	}
	clean := filepath.Clean(root)
	info, err := os.Lstat(clean)
	if err != nil {
		return "", fmt.Errorf("root inválido: %w", err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("root no es un directorio: %s (symlink)", clean)
	}
	if !info.IsDir() {
		return "", fmt.Errorf("root no es un directorio: %s", clean)
	}
	return clean, nil
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "Usage: dicc <command> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  init   crea dicc.toml")
	fmt.Fprintln(w, "  check  valida el proyecto")
	fmt.Fprintln(w, "  index  valida y escribe dicc/")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  --root <dir>  raíz del proyecto (default \".\")")
	fmt.Fprintln(w, "  --no-cache    no usar cache (solo check e index)")
}

// joinRoot devuelve la ruta relativa a la raíz con separadores de la plataforma.
func joinRoot(root, rel string) string {
	return filepath.Join(root, filepath.FromSlash(rel))
}
