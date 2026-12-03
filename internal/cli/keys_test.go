package cli

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

func TestKeysPlain(t *testing.T) {
	root := cliQueryRoot(t)
	code, out, errOut := cliRun(t, "keys", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	want := "DOM.SUB.CORE.ALFA\tsrc/main.go:13\n" +
		"DOM.SUB.CORE.BETA\tsrc/main.go:17\n" +
		"DOM.SUB.CORE.GAMMA\tsrc/main.go:23\n"
	if out != want {
		t.Fatalf("keys = %q, quería %q", out, want)
	}
}

func TestKeysJSON(t *testing.T) {
	root := cliQueryRoot(t)
	code, out, errOut := cliRun(t, "keys", "--json", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(out), &arr); err != nil {
		t.Fatal(err)
	}
	if len(arr) != 3 || arr[0]["id"] != "DOM.SUB.CORE.ALFA" || arr[0]["file"] != "src/main.go" ||
		arr[0]["line"].(float64) != 13 || arr[2]["id"] != "DOM.SUB.CORE.GAMMA" {
		t.Fatalf("keys JSON = %+v", arr)
	}
	if !strings.HasSuffix(out, "\n") {
		t.Fatal("JSON sin \\n final")
	}
}

func TestKeysTree(t *testing.T) {
	root := cliQueryRoot(t)
	code, out, errOut := cliRun(t, "keys", "--tree", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	want := "DOM\n" +
		"  SUB\n" +
		"    CORE\n" +
		"      ALFA  src/main.go:13\n" +
		"      BETA  src/main.go:17\n" +
		"      GAMMA  src/main.go:23\n"
	if out != want {
		t.Fatalf("tree = %q, quería %q", out, want)
	}
}

func TestKeysEmpty(t *testing.T) {
	root := t.TempDir()
	for _, args := range [][]string{
		{"keys", "--root", root},
		{"keys", "--json", "--root", root},
		{"keys", "--tree", "--root", root},
	} {
		code, out, errOut := cliRun(t, args...)
		if code != 0 || out != "" || errOut != "no se encontraron claves //dicc:key\n" {
			t.Fatalf("%v: code=%d out=%q err=%q", args, code, out, errOut)
		}
	}
}

func TestKeysTreeKeyWithChildren(t *testing.T) {
	root := t.TempDir()
	cliWrite(t, root, "src/main.go", `package main

//dicc:key A.B.C.D
//dicc:desc Desc
func D() {}

//dicc:key A.B.C.D.E
//dicc:desc Desc
func E() {}
`)
	code, out, errOut := cliRun(t, "keys", "--tree", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "D  src/main.go:") || !strings.Contains(out, "  E  src/main.go:") {
		t.Fatalf("tree con key y hijos = %q", out)
	}
}

func TestKeysFlagsInvalidos(t *testing.T) {
	root := cliQueryRoot(t)
	casos := [][]string{
		{"keys", "--plain", "--root", root},
		{"keys", "--toon", "--root", root},
		{"keys", "--tree", "--json", "--root", root},
		{"keys", "--no-cache", "--root", root},
		{"keys", "extra", "--root", root},
	}
	for _, args := range casos {
		code, out, errOut := cliRun(t, args...)
		if code != 2 || out != "" || errOut == "" {
			t.Fatalf("%v: code=%d out=%q err=%q", args, code, out, errOut)
		}
	}
}

func TestKeysWarningYCache(t *testing.T) {
	root := t.TempDir()
	cliWrite(t, root, "src/main.go", `package main

//dicc:key DOM.SUB.CORE.ALFA
//dicc:desc Desc
func ALFA() {}

//dicc:key DOM.SUB.CORE.1MAL
//dicc:desc Desc
func X() {}
`)
	code, out, errOut := cliRun(t, "keys", "--root", root)
	if code != 0 || !strings.HasPrefix(out, "DOM.SUB.CORE.ALFA\t") ||
		errOut != "aviso: el código tiene diagnósticos; corré dicc check\n" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !cliExists(t, filepath.Join(root, ".dicc-cache", "model.json")) {
		t.Fatal("keys no creó cache")
	}
	if cliExists(t, filepath.Join(root, "dicc")) {
		t.Fatal("keys creó dicc/")
	}
}
