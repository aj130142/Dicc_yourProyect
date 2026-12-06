package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
)

var (
	diccBin     string
	diccBinErr  error
	diccBinOnce sync.Once
)

func diccBinary(t *testing.T) string {
	t.Helper()
	diccBinOnce.Do(func() {
		dir, err := os.MkdirTemp("", "dicc-bin-*")
		if err != nil {
			diccBinErr = err
			return
		}
		diccBin = filepath.Join(dir, "dicc")
		if runtime.GOOS == "windows" {
			diccBin += ".exe"
		}
		cmd := exec.Command("go", "build", "-o", diccBin, ".")
		if b, err := cmd.CombinedOutput(); err != nil {
			diccBinErr = &buildError{output: string(b), err: err}
		}
	})
	if diccBinErr != nil {
		t.Fatalf("go build del binario: %v", diccBinErr)
	}
	return diccBin
}

type buildError struct {
	output string
	err    error
}

func (e *buildError) Error() string { return e.err.Error() + ": " + e.output }

func ejecutar(t *testing.T, bin string, args ...string) (int, string, string) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	var out, errOut bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errOut
	err := cmd.Run()
	code := 0
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			code = ee.ExitCode()
		} else {
			t.Fatalf("ejecutar %v: %v", args, err)
		}
	}
	return code, out.String(), errOut.String()
}

func escribir(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestMainBinarySinArgs(t *testing.T) {
	bin := diccBinary(t)
	code, out, errOut := ejecutar(t, bin)
	if code != 2 || out != "" || !strings.Contains(errOut, "Usage") {
		t.Fatalf("sin args: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestMainBinaryHelpVersion(t *testing.T) {
	bin := diccBinary(t)
	for _, arg := range []string{"help", "-h", "--help"} {
		code, out, errOut := ejecutar(t, bin, arg)
		if code != 0 || !strings.Contains(out, "Usage: dicc") || errOut != "" {
			t.Fatalf("%s: code=%d out=%q err=%q", arg, code, out, errOut)
		}
	}
	for _, arg := range []string{"version", "--version"} {
		code, out, errOut := ejecutar(t, bin, arg)
		campos := strings.Fields(out)
		if code != 0 || len(campos) != 2 || campos[0] != "dicc" || campos[1] == "" || errOut != "" {
			t.Fatalf("%s: code=%d out=%q err=%q", arg, code, out, errOut)
		}
	}
}

func TestMainBinaryFlujoCompleto(t *testing.T) {
	bin := diccBinary(t)
	root := t.TempDir()

	code, out, errOut := ejecutar(t, bin, "init", "--root", root)
	if code != 0 || errOut != "" || !strings.Contains(out, "ya existe") && !strings.Contains(out, "creado") {
		t.Fatalf("init: code=%d out=%q err=%q", code, out, errOut)
	}
	b1, _ := os.ReadFile(filepath.Join(root, "dicc.toml"))
	code, out, errOut = ejecutar(t, bin, "init", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("segundo init: code=%d out=%q err=%q", code, out, errOut)
	}
	b2, _ := os.ReadFile(filepath.Join(root, "dicc.toml"))
	if !bytes.Equal(b1, b2) {
		t.Fatal("init modificó el archivo existente")
	}

	escribir(t, root, "dicc.toml", "[DOM.SUB.CORE]\ndesc = \"Concepto de humo\"\n")
	escribir(t, root, "src/main.go", "package main\n\n//dicc:key DOM.SUB.CORE.ALFA\n//dicc:desc Descripcion de prueba suficiente\nfunc ALFA() {}\n")

	code, out, errOut = ejecutar(t, bin, "check", "--root", root)
	if code != 0 || errOut != "" || !strings.Contains(out, "0 errores, 0 warnings") {
		t.Fatalf("check: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, errOut = ejecutar(t, bin, "index", "--root", root)
	if code != 0 || errOut != "" || !strings.HasSuffix(out, "dicc/: 1 escritos, 0 sin cambios\n") {
		t.Fatalf("index: code=%d out=%q err=%q", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(root, "dicc", "DOM", "SUB", "CORE.md")); err != nil {
		t.Fatalf("index no generó CORE.md: %v", err)
	}

	code, out, errOut = ejecutar(t, bin, "status", "--root", root)
	if code != 0 || errOut != "" || !strings.Contains(out, "Estado: OPERATIVO") {
		t.Fatalf("status: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, errOut = ejecutar(t, bin, "keys", "--tree", "--root", root)
	if code != 0 || errOut != "" || !strings.Contains(out, "ALFA  src/main.go:") {
		t.Fatalf("keys: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, errOut = ejecutar(t, bin, "ls", "--root", root)
	wantLs := "DOM.SUB.CORE.ALFA\tsrc/main.go:5\t\"Descripcion de prueba suficiente\"\t\n"
	if code != 0 || errOut != "" || out != wantLs {
		t.Fatalf("ls = %q, quería %q", out, wantLs)
	}

	code, out, errOut = ejecutar(t, bin, "get", "DOM.SUB.CORE.ALFA", "--root", root)
	if code != 0 || errOut != "" || !strings.Contains(out, "Key: DOM.SUB.CORE.ALFA") ||
		!strings.Contains(out, "Origen: src/main.go:5 (ALFA)") {
		t.Fatalf("get: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, errOut = ejecutar(t, bin, "path", "DOM.SUB.CORE.ALFA", "--root", root)
	if code != 0 || errOut != "" || out != "src/main.go:5\n" {
		t.Fatalf("path: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, errOut = ejecutar(t, bin, "get", "NO.EXISTE.KEY.X", "--root", root)
	if code != 1 || out != "" || errOut != "key \"NO.EXISTE.KEY.X\" no encontrada\n" {
		t.Fatalf("get missing: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestMainBinaryRootInvalido(t *testing.T) {
	bin := diccBinary(t)
	noExiste := filepath.Join(t.TempDir(), "no-existe")
	code, out, errOut := ejecutar(t, bin, "check", "--root", noExiste)
	if code != 2 || out != "" || errOut == "" {
		t.Fatalf("root inválido: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestMainBinaryStreamsYExit(t *testing.T) {
	bin := diccBinary(t)
	root := t.TempDir()
	escribir(t, root, "src/main.go", `package main

//dicc:key DOM.SUB.CORE.ALFA
//dicc:desc Desc
func ALFA() {}

//dicc:key DOM.SUB.CORE.1MAL
//dicc:desc Desc
func X() {}
`)
	code, out, errOut := ejecutar(t, bin, "ls", "--json", "--root", root)
	if code != 0 {
		t.Fatalf("ls: code=%d", code)
	}
	if errOut != "aviso: el código tiene diagnósticos; corré dicc check\n" {
		t.Fatalf("stderr = %q", errOut)
	}
	if !strings.Contains(out, `"id": "DOM.SUB.CORE.ALFA"`) {
		t.Fatalf("stdout = %q", out)
	}
	if strings.Contains(out, "aviso") {
		t.Fatal("el aviso se mezcló en stdout")
	}

	code, _, _ = ejecutar(t, bin, "find", "--root", root)
	if code != 2 {
		t.Fatalf("find sin texto: code=%d", code)
	}
	code, _, _ = ejecutar(t, bin, "keys", "--plain", "--root", root)
	if code != 2 {
		t.Fatalf("keys --plain: code=%d", code)
	}
}
