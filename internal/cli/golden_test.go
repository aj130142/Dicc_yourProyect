package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Flag -update para regenerar goldens. Uso:
//
//	go test ./internal/cli -run TestGoldenCLI -update
var updateGolden = flag.Bool("update", false, "regenerar golden files")

func goldenFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	cliWrite(t, root, "dicc.toml", `[DOM]
desc = "Dominio de prueba"

[DOM.SUB]
desc = "Subdominio de prueba"

[DOM.SUB.CORE]
desc = "Concepto core del dominio"

[DOM.SUB.OTRO]
desc = "Otro concepto del dominio"
`)
	cliWrite(t, root, "src/assets/nota.txt", "hola\n")
	cliWrite(t, root, "src/main.go", `package main

//go:embed assets/nota.txt
var nota string

//dicc:key DOM.SUB.CORE.ALFA
//dicc:desc Alfa descripción suficientemente larga
//dicc:estado hecho
//dicc:fase Fase 1
//dicc:nota Primera nota
//dicc:nota Segunda nota
//dicc:deps DOM.SUB.CORE.BETA
//dicc:var v Descripción de la variable
//dicc:asset assets/nota.txt
func ALFA() {}

//dicc:key DOM.SUB.CORE.BETA
//dicc:desc Beta descripción suficientemente larga
//dicc:estado pendiente
func BETA() {}

//dicc:key DOM.SUB.OTRO.GAMMA
//dicc:desc Gamma descripción suficientemente larga
func GAMMA() {}
`)
	return root
}

// Invariante: las salidas complejas son estables byte a byte. Cada golden
// incluye exit code, stdout y stderr para fijar el contrato completo.
func TestGoldenCLI(t *testing.T) {
	dir := filepath.Join("..", "..", "testdata", "golden", "cli")
	if *updateGolden {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	casos := []struct {
		name  string
		args  []string
		setup func(t *testing.T, root string)
	}{
		{name: "index", args: []string{"index", "--root", "$ROOT"}},
		{name: "check", args: []string{"check", "--root", "$ROOT"}},
		{
			name: "status",
			args: []string{"status", "--root", "$ROOT"},
			setup: func(t *testing.T, root string) {
				if code, _, errOut := cliRun(t, "index", "--root", root); code != 0 {
					t.Fatalf("index previo al status: code=%d err=%q", code, errOut)
				}
			},
		},
		{
			name: "status-json",
			args: []string{"status", "--json", "--root", "$ROOT"},
			setup: func(t *testing.T, root string) {
				if code, _, errOut := cliRun(t, "index", "--root", root); code != 0 {
					t.Fatalf("index previo al status-json: code=%d err=%q", code, errOut)
				}
			},
		},
		{name: "ls", args: []string{"ls", "--root", "$ROOT"}},
		{name: "ls-json", args: []string{"ls", "--json", "--root", "$ROOT"}},
		{name: "ls-toon", args: []string{"ls", "--toon", "--root", "$ROOT"}},
		{name: "find", args: []string{"find", "alfa", "--root", "$ROOT"}},
		{name: "get", args: []string{"get", "DOM.SUB.CORE.ALFA", "--root", "$ROOT"}},
		{name: "get-json", args: []string{"get", "DOM.SUB.CORE.ALFA", "--json", "--root", "$ROOT"}},
		{name: "path", args: []string{"path", "DOM.SUB.CORE.ALFA", "--root", "$ROOT"}},
		{name: "keys", args: []string{"keys", "--root", "$ROOT"}},
		{name: "keys-json", args: []string{"keys", "--json", "--root", "$ROOT"}},
		{name: "keys-tree", args: []string{"keys", "--tree", "--root", "$ROOT"}},
		{
			name: "check-error",
			args: []string{"check", "--no-cache", "--root", "$ROOT"},
			setup: func(t *testing.T, root string) {
				cliWrite(t, root, "src/diag.go", `package main

//dicc:key DOM.SUB.CORE.SIN
func SIN() {}
`)
			},
		},
		{name: "usage-error", args: []string{"ls", "--json", "--plain"}},
	}

	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			root := goldenFixture(t)
			if c.setup != nil {
				c.setup(t, root)
			}
			args := append([]string(nil), c.args...)
			for i := range args {
				if args[i] == "$ROOT" {
					args[i] = root
				}
			}
			code, out, errOut := cliRun(t, args...)
			got := fmt.Sprintf("=== exit: %d\n=== stdout ===\n%s=== stderr ===\n%s", code, out, errOut)
			p := filepath.Join(dir, c.name+".golden")
			if *updateGolden {
				if err := os.WriteFile(p, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(p)
			if err != nil {
				t.Fatalf("golden ausente (regenerar con -update): %v", err)
			}
			if got != string(want) {
				t.Errorf("golden %s difiere.\n--- got ---\n%s\n--- want ---\n%s", c.name, got, want)
			}
		})
	}
}

// Invariante: --root=<dir> produce exactamente la misma salida que --root <dir>.
func TestRootEqualsTodasLasConsultas(t *testing.T) {
	casos := []struct {
		name string
		args []string
	}{
		{"ls", []string{"ls"}},
		{"find", []string{"find", "alfa"}},
		{"get", []string{"get", "DOM.SUB.CORE.ALFA"}},
		{"path", []string{"path", "DOM.SUB.CORE.ALFA"}},
		{"keys", []string{"keys"}},
		{"status", []string{"status"}},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			root1 := goldenFixture(t)
			root2 := goldenFixture(t)
			args1 := append(append([]string{}, c.args...), "--root", root1)
			args2 := append(append([]string{}, c.args...), "--root="+root2)
			code1, out1, err1 := cliRun(t, args1...)
			code2, out2, err2 := cliRun(t, args2...)
			if code1 != code2 || out1 != out2 || err1 != err2 {
				t.Fatalf("--root y --root= difieren:\n1: %d %q %q\n2: %d %q %q",
					code1, out1, err1, code2, out2, err2)
			}
		})
	}
}
