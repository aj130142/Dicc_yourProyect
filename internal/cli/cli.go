package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/aj130142/Dicc_yourProyect/internal/explore"
	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

type options struct {
	root    string
	noCache bool
	format  string
	tree    bool
	limit   int
	port    int
}

// Version la fija main con el tag del release.
var Version = "dev"

// Run ejecuta la CLI y devuelve el exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}

	command := args[0]
	switch command {
	case "help", "-h", "--help":
		if len(args) > 1 {
			fmt.Fprintf(stderr, "dicc: argumento inesperado %q\n", args[1])
			usage(stderr)
			return 2
		}
		usage(stdout)
		return 0
	case "version", "--version":
		if len(args) > 1 {
			fmt.Fprintf(stderr, "dicc: argumento inesperado %q\n", args[1])
			usage(stderr)
			return 2
		}
		fmt.Fprintf(stdout, "dicc %s\n", Version)
		return 0
	}
	switch command {
	case "init", "check", "index", "explore", "ls", "find", "get", "path", "keys", "status":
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
	switch command {
	case "init", "check", "index", "explore", "ls", "keys", "status":
		if len(positionals) > 0 {
			fmt.Fprintf(stderr, "dicc: argumento inesperado %q\n", positionals[0])
			usage(stderr)
			return 2
		}
	case "find", "get", "path":
		if len(positionals) != 1 {
			fmt.Fprintf(stderr, "dicc: cantidad de argumentos incorrecta para %s\n", command)
			usage(stderr)
			return 2
		}
	}
	if command == "find" && positionals[0] == "" {
		fmt.Fprintln(stderr, "dicc: find requiere un texto no vacío")
		usage(stderr)
		return 2
	}

	clean, err := normalizeRoot(opts.root)
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}
	opts.root = clean
	if opts.format == "" && (command == "ls" || command == "find" || command == "get") {
		opts.format = "plain"
	}
	if command == "keys" && opts.tree && opts.format == "json" {
		fmt.Fprintln(stderr, "dicc: --tree y --json son incompatibles")
		usage(stderr)
		return 2
	}

	switch command {
	case "init":
		return runInit(opts.root, stdout, stderr)
	case "check":
		return runCheck(opts.root, opts.noCache, stdout, stderr)
	case "index":
		return runIndex(opts.root, opts.noCache, stdout, stderr)
	case "explore":
		port := opts.port
		if port < 0 {
			port = explore.DefaultPort
		}
		return runExplore(opts.root, port, stdout, stderr)
	case "ls":
		return runLs(opts.root, opts.format, stdout, stderr)
	case "find":
		return runFind(opts.root, positionals[0], opts.format, opts.limit, stdout, stderr)
	case "get":
		return runGet(opts.root, positionals[0], opts.format, stdout, stderr)
	case "path":
		return runPath(opts.root, positionals[0], stdout, stderr)
	case "keys":
		return runKeys(opts.root, opts.tree, opts.format, stdout, stderr)
	default:
		return runStatus(opts.root, opts.format, stdout, stderr)
	}
}

func parseFlags(command string, args []string) (options, []string, error) {
	opts := options{root: ".", port: -1}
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
		case arg == "--json" || arg == "--plain" || arg == "--toon":
			if !formatAllowed(command, arg) {
				return opts, positionals, fmt.Errorf("flag %s no válido para %s", arg, command)
			}
			f := strings.TrimPrefix(arg, "--")
			if opts.format != "" && opts.format != f {
				return opts, positionals, fmt.Errorf("formatos incompatibles: --%s y %s", opts.format, arg)
			}
			opts.format = f
		case arg == "--tree":
			if command != "keys" {
				return opts, positionals, fmt.Errorf("flag --tree no válido para %s", command)
			}
			opts.tree = true
		case arg == "--limit":
			if command != "find" {
				return opts, positionals, fmt.Errorf("flag --limit no válido para %s", command)
			}
			if i+1 >= len(args) {
				return opts, positionals, fmt.Errorf("flag --limit requiere valor")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n <= 0 {
				return opts, positionals, fmt.Errorf("flag --limit requiere un entero positivo")
			}
			opts.limit = n
		case arg == "--port":
			if command != "explore" {
				return opts, positionals, fmt.Errorf("flag --port no válido para %s", command)
			}
			if i+1 >= len(args) {
				return opts, positionals, fmt.Errorf("flag --port requiere valor")
			}
			i++
			n, err := strconv.Atoi(args[i])
			if err != nil || n < 0 || n > 65535 {
				return opts, positionals, fmt.Errorf("flag --port requiere un entero entre 0 y 65535")
			}
			opts.port = n
		case strings.HasPrefix(arg, "-"):
			return opts, positionals, fmt.Errorf("flag desconocido %q", arg)
		default:
			positionals = append(positionals, arg)
		}
	}
	return opts, positionals, nil
}

func formatAllowed(command, flag string) bool {
	switch command {
	case "ls", "find":
		return flag == "--json" || flag == "--plain" || flag == "--toon"
	case "get":
		return flag == "--json" || flag == "--plain"
	case "keys", "status":
		return flag == "--json"
	}
	return false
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

func loadForQuery(root string, stderr io.Writer) (*index.LoadResult, int) {
	load, err := index.Load(root, index.Options{})
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return nil, 2
	}
	if index.HasErrors(load.Diagnostics) {
		fmt.Fprintln(stderr, "aviso: el código tiene diagnósticos; corré dicc check")
	}
	return load, 0
}

func usage(w io.Writer) {
	fmt.Fprintln(w, "Usage: dicc <command> [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	fmt.Fprintln(w, "  init   crea dicc.toml")
	fmt.Fprintln(w, "  check  valida el proyecto")
	fmt.Fprintln(w, "  index  valida y escribe dicc/ (legacy, opcional)")
	fmt.Fprintln(w, "  explore abre el explorador visual local")
	fmt.Fprintln(w, "  ls     lista compacta de claves")
	fmt.Fprintln(w, "  find   busca por texto en id/desc")
	fmt.Fprintln(w, "  get    ficha completa de una key")
	fmt.Fprintln(w, "  path   archivo:línea de una key")
	fmt.Fprintln(w, "  keys   lista de claves y origen")
	fmt.Fprintln(w, "  status estado del proyecto")
	fmt.Fprintln(w, "  help    muestra esta ayuda")
	fmt.Fprintln(w, "  version muestra la versión")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  --root <dir>  raíz del proyecto (default \".\")")
	fmt.Fprintln(w, "  --no-cache    no usar cache (solo check e index)")
	fmt.Fprintln(w, "  --plain       salida de texto (ls/find/get)")
	fmt.Fprintln(w, "  --json        salida JSON (ls/find/get/keys/status)")
	fmt.Fprintln(w, "  --toon        salida TOON (solo ls/find)")
	fmt.Fprintln(w, "  --tree        árbol de prefijos (solo keys)")
	fmt.Fprintln(w, "  --limit <n>   máximo de resultados (solo find)")
	fmt.Fprintln(w, "  --port <n>    puerto loopback del explorador (solo explore; 0 = libre)")
}

// joinRoot devuelve la ruta relativa a la raíz con separadores de la plataforma.
func joinRoot(root, rel string) string {
	return filepath.Join(root, filepath.FromSlash(rel))
}
