package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

func cliQueryRoot(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	cliCopyPath(t, filepath.Join("..", "..", "testdata", "query", "proyecto"), dst)
	return dst
}

func TestLsPlain(t *testing.T) {
	root := cliQueryRoot(t)
	code, out, errOut := cliRun(t, "ls", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	want := "DOM.SUB.CORE.ALFA\tsrc/main.go:13\t\"Descripción con \\\"comillas\\\", barra \\\\ y tab\\tfin\"\thecho\n" +
		"DOM.SUB.CORE.BETA\tsrc/main.go:17\t\"Beta\"\t\n" +
		"DOM.SUB.CORE.GAMMA\tsrc/main.go:23\t\"Gamma\"\ten progreso\n"
	if out != want {
		t.Fatalf("ls = %q, quería %q", out, want)
	}
}

func TestLsJSON(t *testing.T) {
	root := cliQueryRoot(t)
	code, out, errOut := cliRun(t, "ls", "--json", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(out), &arr); err != nil {
		t.Fatalf("JSON inválido: %v (%q)", err, out)
	}
	if len(arr) != 3 {
		t.Fatalf("array = %d", len(arr))
	}
	if arr[0]["id"] != "DOM.SUB.CORE.ALFA" || arr[0]["file"] != "src/main.go" ||
		arr[0]["line"].(float64) != 13 || arr[0]["estado"] != "hecho" {
		t.Fatalf("ALFA = %+v", arr[0])
	}
	if _, ok := arr[1]["estado"]; ok {
		t.Fatalf("BETA no omitió estado: %+v", arr[1])
	}
	if !strings.HasSuffix(out, "\n") {
		t.Fatal("JSON sin \\n final")
	}
}

func TestLsTOON(t *testing.T) {
	root := cliQueryRoot(t)
	code, out, errOut := cliRun(t, "ls", "--toon", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	want := "keys[3]{id,file,line,desc,estado}:\n" +
		"  DOM.SUB.CORE.ALFA,src/main.go,13,\"Descripción con \\\"comillas\\\", barra \\\\ y tab\\tfin\",hecho\n" +
		"  DOM.SUB.CORE.BETA,src/main.go,17,\"Beta\",\n" +
		"  DOM.SUB.CORE.GAMMA,src/main.go,23,\"Gamma\",\"en progreso\"\n"
	if out != want {
		t.Fatalf("toon = %q, quería %q", out, want)
	}
}

func TestFindMatch(t *testing.T) {
	root := cliQueryRoot(t)
	code, out, errOut := cliRun(t, "find", "alfa", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !strings.HasPrefix(out, "DOM.SUB.CORE.ALFA\tsrc/main.go:13\t\"") {
		t.Fatalf("find = %q", out)
	}
	if strings.Contains(out, "BETA") || strings.Contains(out, "GAMMA") {
		t.Fatalf("find devolvió de más: %q", out)
	}

	code, out, _ = cliRun(t, "find", "beta", "--json", "--root", root)
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 1 || arr[0]["id"] != "DOM.SUB.CORE.BETA" {
		t.Fatalf("find JSON = %q (%v)", out, err)
	}
}

func TestFindVacio(t *testing.T) {
	root := cliQueryRoot(t)
	for _, args := range [][]string{
		{"find", "zzz", "--root", root},
		{"find", "zzz", "--json", "--root", root},
		{"find", "zzz", "--toon", "--root", root},
	} {
		code, out, errOut := cliRun(t, args...)
		if code != 0 || errOut != "" {
			t.Fatalf("%v: code=%d err=%q", args, code, errOut)
		}
		switch {
		case strings.Contains(strings.Join(args, " "), "--json"):
			if out != "[]\n" {
				t.Fatalf("%v: %q", args, out)
			}
		case strings.Contains(strings.Join(args, " "), "--toon"):
			if out != "keys[0]{id,file,line,desc,estado}:\n" {
				t.Fatalf("%v: %q", args, out)
			}
		default:
			if out != "" {
				t.Fatalf("%v: %q", args, out)
			}
		}
	}

	code, _, errOut := cliRun(t, "find", "", "--root", root)
	if code != 2 || errOut == "" {
		t.Fatalf("find vacío: code=%d err=%q", code, errOut)
	}
	code, _, errOut = cliRun(t, "find", "--root", root)
	if code != 2 || errOut == "" {
		t.Fatalf("find sin args: code=%d err=%q", code, errOut)
	}
}

func TestGetPlain(t *testing.T) {
	root := cliQueryRoot(t)
	code, out, errOut := cliRun(t, "get", "DOM.SUB.CORE.ALFA", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	want := "Key: DOM.SUB.CORE.ALFA\n" +
		"Desc: Descripción con \"comillas\", barra \\ y tab\tfin\n" +
		"Estado: hecho\n" +
		"Origen: src/main.go:13 (ALFA)\n" +
		"Deps: DOM.SUB.CORE.BETA\n" +
		"Assets: src/assets/logo.txt\n" +
		"Notas:\n  - primera nota\n  - segunda nota\n"
	if out != want {
		t.Fatalf("get = %q, quería %q", out, want)
	}

	code, out, _ = cliRun(t, "get", "DOM.SUB.CORE.GAMMA", "--root", root)
	if code != 0 {
		t.Fatalf("code=%d", code)
	}
	if !strings.Contains(out, "Estado: en progreso\n") ||
		!strings.Contains(out, "Variables:\n  - v: Una variable\n") {
		t.Fatalf("get GAMMA = %q", out)
	}
}

func TestGetJSON(t *testing.T) {
	root := cliQueryRoot(t)
	code, out, errOut := cliRun(t, "get", "DOM.SUB.CORE.ALFA", "--json", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	var obj map[string]any
	if err := json.Unmarshal([]byte(out), &obj); err != nil {
		t.Fatal(err)
	}
	if obj["id"] != "DOM.SUB.CORE.ALFA" || obj["desc"] == "" ||
		obj["file"] != "src/main.go" || obj["line"].(float64) != 13 ||
		obj["estado"] != "hecho" || obj["simbolo"] != "ALFA" {
		t.Fatalf("get JSON = %+v", obj)
	}
	if _, ok := obj["vars"]; ok {
		t.Fatal("ALFA no debería tener vars")
	}
}

func TestGetPathMissing(t *testing.T) {
	root := cliQueryRoot(t)
	for _, cmd := range []string{"get", "path"} {
		code, out, errOut := cliRun(t, cmd, "NO.EXISTE.KEY.X", "--root", root)
		if code != 1 || out != "" || errOut != "key \"NO.EXISTE.KEY.X\" no encontrada\n" {
			t.Fatalf("%s: code=%d out=%q err=%q", cmd, code, out, errOut)
		}
	}
}

func TestPath(t *testing.T) {
	root := cliQueryRoot(t)
	code, out, errOut := cliRun(t, "path", "DOM.SUB.CORE.ALFA", "--root", root)
	if code != 0 || errOut != "" || out != "src/main.go:13\n" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestQueryWarning(t *testing.T) {
	root := t.TempDir()
	cliWrite(t, root, "src/main.go", `package main

//dicc:key DOM.SUB.CORE.ALFA
//dicc:desc Desc
func ALFA() {}

//dicc:key DOM.SUB.CORE.1MAL
//dicc:desc Desc
func X() {}
`)
	code, out, errOut := cliRun(t, "ls", "--root", root)
	if code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if errOut != "aviso: el código tiene diagnósticos; corré dicc check\n" {
		t.Fatalf("stderr = %q", errOut)
	}
	if !strings.HasPrefix(out, "DOM.SUB.CORE.ALFA\t") {
		t.Fatalf("stdout = %q", out)
	}
}

func TestQueryPathsConNewline(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("nombres de archivo POSIX no válidos en Windows")
	}
	root := t.TempDir()
	cliWrite(t, root, "src/a\nb.go", `package main

//dicc:key DOM.SUB.CORE.ALFA
//dicc:desc Desc
func ALFA() {}
`)

	code, out, errOut := cliRun(t, "ls", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("ls: code=%d err=%q", code, errOut)
	}
	if want := "DOM.SUB.CORE.ALFA\tsrc/a\\nb.go:5\t\"Desc\"\t\n"; out != want {
		t.Fatalf("ls = %q, quería %q", out, want)
	}
	if strings.Count(out, "\n") != 1 {
		t.Fatalf("ls rompió la línea: %q", out)
	}

	code, out, errOut = cliRun(t, "find", "alfa", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("find: code=%d err=%q", code, errOut)
	}
	if want := "DOM.SUB.CORE.ALFA\tsrc/a\\nb.go:5\t\"Desc\"\n"; out != want {
		t.Fatalf("find = %q, quería %q", out, want)
	}

	code, out, errOut = cliRun(t, "path", "DOM.SUB.CORE.ALFA", "--root", root)
	if code != 0 || errOut != "" || out != "src/a\\nb.go:5\n" {
		t.Fatalf("path: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, errOut = cliRun(t, "keys", "--root", root)
	if code != 0 || errOut != "" || out != "DOM.SUB.CORE.ALFA\tsrc/a\\nb.go:5\n" {
		t.Fatalf("keys: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, errOut = cliRun(t, "keys", "--tree", "--root", root)
	if code != 0 || errOut != "" || !strings.HasSuffix(out, "  src/a\\nb.go:5\n") {
		t.Fatalf("keys --tree: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, errOut = cliRun(t, "get", "DOM.SUB.CORE.ALFA", "--root", root)
	if code != 0 || errOut != "" || !strings.Contains(out, "Origen: src/a\\nb.go:5 (ALFA)\n") {
		t.Fatalf("get: code=%d out=%q err=%q", code, out, errOut)
	}

	code, out, errOut = cliRun(t, "ls", "--toon", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("ls --toon: code=%d err=%q", code, errOut)
	}
	wantTOON := "keys[1]{id,file,line,desc,estado}:\n" +
		"  DOM.SUB.CORE.ALFA,\"src/a\\nb.go\",5,\"Desc\",\n"
	if out != wantTOON {
		t.Fatalf("ls --toon = %q, quería %q", out, wantTOON)
	}

	code, out, errOut = cliRun(t, "ls", "--json", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("ls --json: code=%d err=%q", code, errOut)
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 1 {
		t.Fatalf("JSON = %q (%v)", out, err)
	}
	if arr[0]["file"] != "src/a\nb.go" || arr[0]["line"].(float64) != 5 {
		t.Fatalf("JSON = %+v", arr[0])
	}
}

func TestQueryPathsConTabYBackslash(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("nombres de archivo POSIX no válidos en Windows")
	}
	root := t.TempDir()
	cliWrite(t, root, "src/a\tb\\c.go", `package main

//dicc:key DOM.SUB.CORE.ALFA
//dicc:desc Desc
func ALFA() {}
`)

	code, out, errOut := cliRun(t, "ls", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("ls: code=%d err=%q", code, errOut)
	}
	if want := "DOM.SUB.CORE.ALFA\tsrc/a\\tb\\\\c.go:5\t\"Desc\"\t\n"; out != want {
		t.Fatalf("ls = %q, quería %q", out, want)
	}
	if strings.Count(out, "\n") != 1 {
		t.Fatalf("ls rompió la línea: %q", out)
	}

	code, out, errOut = cliRun(t, "ls", "--toon", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("ls --toon: code=%d err=%q", code, errOut)
	}
	wantTOON := "keys[1]{id,file,line,desc,estado}:\n" +
		"  DOM.SUB.CORE.ALFA,\"src/a\\tb\\\\c.go\",5,\"Desc\",\n"
	if out != wantTOON {
		t.Fatalf("ls --toon = %q, quería %q", out, wantTOON)
	}

	code, out, errOut = cliRun(t, "ls", "--json", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("ls --json: code=%d err=%q", code, errOut)
	}
	var arr []map[string]any
	if err := json.Unmarshal([]byte(out), &arr); err != nil || len(arr) != 1 {
		t.Fatalf("JSON = %q (%v)", out, err)
	}
	if arr[0]["file"] != "src/a\tb\\c.go" {
		t.Fatalf("JSON = %+v", arr[0])
	}
}

func TestDiagnosticPathConNewline(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("nombres de archivo POSIX no válidos en Windows")
	}
	root := cliCopyOK(t)
	cliWrite(t, root, "src/a\nb.go", `package main

//dicc:key DOM.SUB.CORE.NUEVA
func NUEVA() {}
`)
	code, out, errOut := cliRun(t, "check", "--root", root)
	if code != 1 || errOut != "" {
		t.Fatalf("check: code=%d err=%q", code, errOut)
	}
	want := "src/a\\nb.go:3: error D008: key \"DOM.SUB.CORE.NUEVA\" sin dicc:desc\n" +
		"1 errores, 0 warnings\n"
	if out != want {
		t.Fatalf("check = %q, quería %q", out, want)
	}
	if strings.Count(out, "\n") != 2 {
		t.Fatalf("check rompió la línea: %q", out)
	}
}

func TestDiagnosticMensajeConPathNewline(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("nombres de archivo POSIX no válidos en Windows")
	}
	for _, nombre := range []string{"src/a\nb.go", "src/a\rb.go", "src/a\r\nb.go"} {
		t.Run(fmt.Sprintf("%q", nombre), func(t *testing.T) {
			root := cliCopyOK(t)
			fuente := `package main

//dicc:key DOM.SUB.CORE.NUEVA
//dicc:desc Descripción suficiente
func NUEVA() {}
`
			cliWrite(t, root, nombre, fuente)
			cliWrite(t, root, "src/z.go", fuente)

			code, out, errOut := cliRun(t, "check", "--root", root)
			if code != 1 || errOut != "" {
				t.Fatalf("check: code=%d err=%q", code, errOut)
			}
			esc := index.EscapePath(nombre)
			want := "src/z.go:5: error D007: key \"DOM.SUB.CORE.NUEVA\" duplicada " +
				"(ya declarada en " + esc + ":5)\n1 errores, 0 warnings\n"
			if out != want {
				t.Fatalf("check = %q, quería %q", out, want)
			}
			if strings.Count(out, "\n") != 2 {
				t.Fatalf("check rompió la línea: %q", out)
			}
		})
	}
}

func TestQueryGeneratesCache(t *testing.T) {
	root := cliQueryRoot(t)
	code, _, errOut := cliRun(t, "ls", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !cliExists(t, filepath.Join(root, ".dicc-cache", "model.json")) {
		t.Fatal("ls no generó cache")
	}
	if cliExists(t, filepath.Join(root, "dicc")) {
		t.Fatal("ls creó dicc/")
	}
}

func TestQueryReadOnly(t *testing.T) {
	root := cliQueryRoot(t)
	antes := cliSnapshot(t, root)
	if code, _, _ := cliRun(t, "ls", "--root", root); code != 0 {
		t.Fatal("ls falló")
	}
	despues := cliSnapshot(t, root)
	for k, v := range antes {
		if despues[k] != v {
			t.Fatalf("query modificó %s", k)
		}
	}
	for k := range despues {
		if strings.HasPrefix(k, ".dicc-cache/") || k == ".dicc-cache" {
			continue
		}
		if _, ok := antes[k]; !ok {
			t.Fatalf("query creó %s", k)
		}
	}
}

func TestQueryFlagsInvalidos(t *testing.T) {
	root := cliQueryRoot(t)
	casos := [][]string{
		{"ls", "--json", "--plain", "--root", root},
		{"get", "--toon", "--root", root},
		{"path", "--json", "--root", root},
		{"ls", "--tree", "--root", root},
		{"ls", "--no-cache", "--root", root},
		{"ls", "extra", "--root", root},
		{"get", "--root", root},
		{"path", "--root", root},
	}
	for _, args := range casos {
		code, out, errOut := cliRun(t, args...)
		if code != 2 || out != "" || errOut == "" {
			t.Fatalf("%v: code=%d out=%q err=%q", args, code, out, errOut)
		}
	}

	code, out, errOut := cliRun(t, "find", "beta", "--toon", "--root", root)
	if code != 0 || errOut != "" || !strings.HasPrefix(out, "keys[1]{") {
		t.Fatalf("find --toon: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestQueryVacio(t *testing.T) {
	root := t.TempDir()
	code, out, errOut := cliRun(t, "ls", "--root", root)
	if code != 0 || errOut != "" || out != "" {
		t.Fatalf("ls vacío: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = cliRun(t, "ls", "--json", "--root", root)
	if code != 0 || errOut != "" || out != "[]\n" {
		t.Fatalf("ls JSON vacío: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = cliRun(t, "ls", "--toon", "--root", root)
	if code != 0 || errOut != "" || out != "keys[0]{id,file,line,desc,estado}:\n" {
		t.Fatalf("ls TOON vacío: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestQueryRootInvalido(t *testing.T) {
	noExiste := filepath.Join(t.TempDir(), "no-existe")
	code, out, errOut := cliRun(t, "ls", "--root", noExiste)
	if code != 2 || out != "" || errOut == "" {
		t.Fatalf("root inválido: code=%d out=%q err=%q", code, out, errOut)
	}
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	code, out, errOut = cliRun(t, "ls", "--root", link)
	if code != 2 || out != "" || errOut == "" {
		t.Fatalf("root symlink: code=%d out=%q err=%q", code, out, errOut)
	}
}
