package cli

import (
	"net"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

func TestExploreFlagsInvalidos(t *testing.T) {
	root := t.TempDir()
	casos := []struct {
		name string
		args []string
	}{
		{"puerto no numérico", []string{"explore", "--port", "x", "--root", root}},
		{"puerto negativo", []string{"explore", "--port", "-1", "--root", root}},
		{"puerto alto", []string{"explore", "--port", "70000", "--root", root}},
		{"puerto sin valor", []string{"explore", "--port"}},
		{"puerto en otro comando", []string{"check", "--port", "8765", "--root", root}},
		{"posicional sobrante", []string{"explore", "foo", "--root", root}},
		{"formato no válido", []string{"explore", "--json", "--root", root}},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			code, out, errOut := cliRun(t, c.args...)
			if code != 2 {
				t.Fatalf("code=%d, quería 2 (out=%q err=%q)", code, out, errOut)
			}
			if errOut == "" {
				t.Fatal("stderr vacío")
			}
		})
	}
}

func TestExplorePuertoOcupado(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("la semántica de bind de Windows no es estable para este test")
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)

	code, _, errOut := cliRun(t, "explore", "--port", port, "--root", t.TempDir())
	if code != 2 || !strings.Contains(errOut, "no se pudo abrir el puerto") {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
}

func TestUsageIncluyeExplore(t *testing.T) {
	code, out, errOut := cliRun(t, "help")
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "explore") || !strings.Contains(out, "legacy") {
		t.Fatalf("la ayuda no menciona explore/legacy:\n%s", out)
	}
}
