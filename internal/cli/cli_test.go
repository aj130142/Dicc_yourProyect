package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strings"
	"testing"
)

func cliRun(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func cliCopyPath(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.Create(target)
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func cliCopyOK(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	cliCopyPath(t, filepath.Join("..", "..", "testdata", "ok"), dst)
	return dst
}

func cliCopyErrores(t *testing.T, nombre string) string {
	t.Helper()
	dst := t.TempDir()
	cliCopyPath(t, filepath.Join("..", "..", "testdata", "errores", nombre), dst)
	return dst
}

func cliWrite(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func cliSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if rel == ".dicc-cache" || strings.HasPrefix(rel, ".dicc-cache/") {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			out[rel] = "dir"
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[rel] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func cliTree(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	if _, err := os.Stat(root); err != nil {
		return out
	}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = string(b)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func cliCompareTrees(t *testing.T, got, want map[string]string) {
	t.Helper()
	var rutas []string
	for r := range got {
		rutas = append(rutas, r)
	}
	for r := range want {
		if _, ok := got[r]; !ok {
			rutas = append(rutas, r)
		}
	}
	sort.Strings(rutas)
	for _, r := range rutas {
		g, okG := got[r]
		w, okW := want[r]
		if !okG {
			t.Errorf("falta %s", r)
			continue
		}
		if !okW {
			t.Errorf("sobra %s", r)
			continue
		}
		if g != w {
			t.Errorf("%s difiere:\n got=%q\nwant=%q", r, g, w)
		}
	}
}

func cliExists(t *testing.T, p string) bool {
	t.Helper()
	_, err := os.Stat(p)
	return err == nil
}

// ---------------- init ----------------

func TestInitCreaYNoModifica(t *testing.T) {
	root := t.TempDir()
	esperado := filepath.Join(root, "dicc.toml")

	code, out, errOut := cliRun(t, "init", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("init: code=%d out=%q err=%q", code, out, errOut)
	}
	if out != fmt.Sprintf("dicc.toml creado en %s\n", esperado) {
		t.Fatalf("stdout = %q", out)
	}
	b, err := os.ReadFile(esperado)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != skeleton {
		t.Fatalf("esqueleto distinto:\n%q", string(b))
	}
	if cliExists(t, filepath.Join(root, "dicc")) || cliExists(t, filepath.Join(root, ".dicc-cache")) {
		t.Fatal("init creó dicc/ o .dicc-cache/")
	}

	code, out, errOut = cliRun(t, "init", "--root="+root)
	if code != 0 || errOut != "" {
		t.Fatalf("segundo init: code=%d out=%q err=%q", code, out, errOut)
	}
	if out != fmt.Sprintf("dicc.toml ya existe en %s, no se modificó\n", esperado) {
		t.Fatalf("segundo stdout = %q", out)
	}
	b2, err := os.ReadFile(esperado)
	if err != nil {
		t.Fatal(err)
	}
	if string(b2) != string(b) {
		t.Fatal("init modificó el esqueleto")
	}
}

func TestInitRootInvalido(t *testing.T) {
	code, _, errOut := cliRun(t, "init", "--root", filepath.Join(t.TempDir(), "no-existe"))
	if code != 2 || errOut == "" {
		t.Fatalf("root inexistente: code=%d err=%q", code, errOut)
	}
	archivo := filepath.Join(t.TempDir(), "root.txt")
	if err := os.WriteFile(archivo, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errOut = cliRun(t, "init", "--root", archivo)
	if code != 2 || errOut == "" {
		t.Fatalf("root archivo: code=%d err=%q", code, errOut)
	}
	code, _, errOut = cliRun(t, "init", "--root=")
	if code != 2 || errOut == "" {
		t.Fatalf("root vacío: code=%d err=%q", code, errOut)
	}
}

func TestInitDiccTomlDirectorio(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "dicc.toml"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := cliRun(t, "init", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.Contains(out, "ya existe") {
		t.Fatalf("stdout = %q", out)
	}
}

// ---------------- check ----------------

func TestCheckInitSinCodigo(t *testing.T) {
	root := t.TempDir()
	if code, _, _ := cliRun(t, "init", "--root", root); code != 0 {
		t.Fatalf("init code=%d", code)
	}
	code, out, errOut := cliRun(t, "check", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("check: code=%d out=%q err=%q", code, out, errOut)
	}
	if out != "0 errores, 0 warnings\n" {
		t.Fatalf("stdout = %q", out)
	}
	if cliExists(t, filepath.Join(root, "dicc")) || cliExists(t, filepath.Join(root, ".dicc-cache")) {
		t.Fatal("check creó dicc/ o .dicc-cache/")
	}
}

func TestCheckSinDiccToml(t *testing.T) {
	root := t.TempDir()
	cliWrite(t, root, "src/main.go", "package main\n\n//dicc:key DOM.SUB.CORE.X\n//dicc:desc Descripcion suficientemente larga\nfunc X() {}\n")
	code, out, errOut := cliRun(t, "check", "--root", root)
	if code != 1 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	want := "dicc.toml: error D011: dicc.toml no encontrado\n" +
		"  Pasos:\n" +
		"  1. dicc init\n" +
		"  2. dicc keys --tree\n" +
		"  3. completar dicc.toml con esas claves y su desc\n" +
		"  4. dicc check\n" +
		"  5. dicc index\n" +
		"1 errores, 0 warnings\n"
	if out != want {
		t.Fatalf("stdout = %q, quería %q", out, want)
	}
	if strings.Contains(out, "D013") {
		t.Fatal("apareció D013 sin taxonomía")
	}
}

func TestCheckDiccTomlVacio(t *testing.T) {
	root := t.TempDir()
	cliWrite(t, root, "src/main.go", "package main\n\n//dicc:key DOM.SUB.CORE.X\n//dicc:desc Descripcion suficientemente larga\nfunc X() {}\n")
	cliWrite(t, root, "dicc.toml", "")
	code, out, errOut := cliRun(t, "check", "--root", root)
	if code != 1 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	want := "dicc.toml: error D011: dicc.toml está vacío y el código tiene 1 claves\n" +
		"  Corré dicc keys --tree para verlas y completá dicc.toml.\n" +
		"1 errores, 0 warnings\n"
	if out != want {
		t.Fatalf("stdout = %q, quería %q", out, want)
	}
}

func TestCheckD010Formato(t *testing.T) {
	root := t.TempDir()
	cliWrite(t, root, "dicc.toml", "[DOM.SUB.CORE]\ndesc=\"Concepto de prueba suficientemente largo\"\n")
	cliWrite(t, root, "src/main.go", "package main\n\n//go:embed noexiste.txt\nvar _ = 0\n\n//dicc:key DOM.SUB.CORE.X\n//dicc:desc Descripcion suficientemente larga\n//dicc:asset noexiste.txt\nfunc X() {}\n")
	code, out, errOut := cliRun(t, "check", "--root", root)
	if code != 1 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.Contains(out, "src/main.go:") || !strings.Contains(out, "error D010: asset \"src/noexiste.txt\" no existe en disco") {
		t.Fatalf("stdout = %q", out)
	}
	if !strings.HasSuffix(out, "1 errores, 0 warnings\n") {
		t.Fatalf("resumen = %q", out)
	}
}

func TestCheckOK(t *testing.T) {
	root := cliCopyOK(t)
	code, out, errOut := cliRun(t, "check", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if out != "0 errores, 0 warnings\n" {
		t.Fatalf("stdout = %q", out)
	}
}

func TestCheckNoEscribe(t *testing.T) {
	root := cliCopyOK(t)
	antes := cliSnapshot(t, root)
	if code, _, _ := cliRun(t, "check", "--root", root); code != 0 {
		t.Fatalf("check code=%d", code)
	}
	despues := cliSnapshot(t, root)
	if !reflect.DeepEqual(antes, despues) {
		t.Fatal("check modificó el root")
	}
}

func TestCheckOrphan(t *testing.T) {
	root := cliCopyOK(t)
	cliWrite(t, root, "dicc/huerfano.md", "<!-- autogenerado por dicc; no editar a mano -->\nx\n")
	cliWrite(t, root, "dicc/manual.md", "documento escrito a mano\n")
	code, out, errOut := cliRun(t, "check", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.Contains(out, "dicc/huerfano.md: warning D103: archivo huérfano \"dicc/huerfano.md\" en dicc/") {
		t.Fatalf("stdout = %q", out)
	}
	if !strings.HasSuffix(out, "0 errores, 1 warnings\n") {
		t.Fatalf("resumen = %q", out)
	}
}

// ---------------- index ----------------

func TestIndexGolden(t *testing.T) {
	root := cliCopyOK(t)
	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.HasSuffix(out, "dicc/: 4 escritos, 0 sin cambios\n") {
		t.Fatalf("stdout = %q", out)
	}
	want := cliTree(t, filepath.Join("..", "..", "testdata", "ok", "expected"))
	got := cliTree(t, filepath.Join(root, "dicc"))
	cliCompareTrees(t, got, want)
}

func TestIndexIdempotente(t *testing.T) {
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatalf("primer index code=%d", code)
	}
	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("segundo index: code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.HasSuffix(out, "dicc/: 0 escritos, 4 sin cambios\n") {
		t.Fatalf("stdout = %q", out)
	}
}

func TestIndexActualiza(t *testing.T) {
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatalf("primer index code=%d", code)
	}
	cliWrite(t, root, "dicc/DOM/SUB/CORE.md", "contenido viejo\n")
	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.HasSuffix(out, "dicc/: 1 escritos, 3 sin cambios\n") {
		t.Fatalf("stdout = %q", out)
	}
	want := cliTree(t, filepath.Join("..", "..", "testdata", "ok", "expected"))
	got := cliTree(t, filepath.Join(root, "dicc"))
	cliCompareTrees(t, got, want)
}

func TestIndexNoBorra(t *testing.T) {
	root := cliCopyOK(t)
	cliWrite(t, root, "dicc/huerfano.md", "<!-- autogenerado por dicc; no editar a mano -->\nx\n")
	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.Contains(out, "warning D103") {
		t.Fatalf("stdout = %q", out)
	}
	if !strings.HasSuffix(out, "dicc/: 4 escritos, 0 sin cambios\n") {
		t.Fatalf("stdout = %q", out)
	}
	if !cliExists(t, filepath.Join(root, "dicc", "huerfano.md")) {
		t.Fatal("index borró el huérfano")
	}
}

func TestIndexConErroresNoEscribe(t *testing.T) {
	root := cliCopyErrores(t, "D010")
	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 1 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.Contains(out, "error D010") {
		t.Fatalf("stdout = %q", out)
	}
	if cliExists(t, filepath.Join(root, "dicc")) {
		t.Fatal("index con errores escribió dicc/")
	}
}

func TestIndexD016NoEscribe(t *testing.T) {
	root := cliCopyErrores(t, "D016")
	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 1 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.Contains(out, "error D016") {
		t.Fatalf("stdout = %q", out)
	}
	if cliExists(t, filepath.Join(root, "dicc")) {
		t.Fatal("index con D016 escribió")
	}
}

func TestIndexSinDiccTomlNoEscribe(t *testing.T) {
	root := t.TempDir()
	cliWrite(t, root, "src/main.go", "package main\n\n//dicc:key DOM.SUB.CORE.X\n//dicc:desc Descripcion suficientemente larga\nfunc X() {}\n")
	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 1 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.Contains(out, "error D011") {
		t.Fatalf("stdout = %q", out)
	}
	if cliExists(t, filepath.Join(root, "dicc")) {
		t.Fatal("index sin dicc.toml escribió")
	}
}

func TestIndexVacio(t *testing.T) {
	root := t.TempDir()
	if code, _, _ := cliRun(t, "init", "--root", root); code != 0 {
		t.Fatalf("init code=%d", code)
	}
	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.Contains(out, "0 errores, 0 warnings\n") || !strings.HasSuffix(out, "dicc/: 0 escritos, 0 sin cambios\n") {
		t.Fatalf("stdout = %q", out)
	}
	if cliExists(t, filepath.Join(root, "dicc")) {
		t.Fatal("index vacío creó dicc/")
	}
}

func TestIndexNoCache(t *testing.T) {
	root1 := cliCopyOK(t)
	root2 := cliCopyOK(t)
	code1, out1, err1 := cliRun(t, "index", "--root", root1)
	code2, out2, err2 := cliRun(t, "index", "--root", root2, "--no-cache")
	if code1 != 0 || code2 != 0 || err1 != "" || err2 != "" {
		t.Fatalf("codes=%d/%d errs=%q/%q", code1, code2, err1, err2)
	}
	if out1 != out2 {
		t.Fatalf("salidas difieren: %q vs %q", out1, out2)
	}
	if !reflect.DeepEqual(cliTree(t, filepath.Join(root1, "dicc")), cliTree(t, filepath.Join(root2, "dicc"))) {
		t.Fatal("árboles difieren")
	}
	if !cliExists(t, filepath.Join(root1, ".dicc-cache")) {
		t.Fatal("index con cache no creó .dicc-cache")
	}
	if cliExists(t, filepath.Join(root2, ".dicc-cache")) {
		t.Fatal("index --no-cache creó .dicc-cache")
	}
}

func TestIndexFileMode(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows no tiene permisos POSIX")
	}
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatalf("index code=%d", code)
	}
	info, err := os.Stat(filepath.Join(root, "dicc", "DOM", "SUB", "CORE.md"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o644 {
		t.Fatalf("modo = %o", info.Mode().Perm())
	}
}

// ---------------- flags y root ----------------

func TestFlagsYRoot(t *testing.T) {
	root := t.TempDir()
	casos := []struct {
		name string
		args []string
		code int
	}{
		{"sin args", nil, 2},
		{"comando desconocido", []string{"nope"}, 2},
		{"comando no implementado", []string{"nope2"}, 2},
		{"init no-cache", []string{"init", "--no-cache", "--root", root}, 2},
		{"check sin root", []string{"check", "--root"}, 2},
		{"flag desconocido", []string{"check", "--foo", "--root", root}, 2},
		{"posicional sobrante", []string{"check", "foo", "--root", root}, 2},
		{"root vacío", []string{"init", "--root="}, 2},
		{"root inexistente", []string{"check", "--root", filepath.Join(root, "no-existe")}, 2},
		{"root archivo", []string{"index", "--root", filepath.Join(root, "f.txt")}, 2},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			if c.name == "root archivo" {
				cliWrite(t, root, "f.txt", "x")
			}
			code, out, errOut := cliRun(t, c.args...)
			if code != c.code {
				t.Fatalf("code=%d, quería %d (out=%q err=%q)", code, c.code, out, errOut)
			}
			if c.code == 2 && errOut == "" {
				t.Fatal("stderr vacío en error de uso")
			}
		})
	}

	code, out, errOut := cliRun(t, "init", "--root="+root)
	if code != 0 || errOut != "" || !strings.Contains(out, "dicc.toml creado en ") {
		t.Fatalf("init --root=: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = cliRun(t, "check", "--no-cache", "--root="+root)
	if code != 0 || errOut != "" || !strings.Contains(out, "0 errores, 0 warnings") {
		t.Fatalf("check --no-cache: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestRootInvalidoCheckIndex(t *testing.T) {
	noExiste := filepath.Join(t.TempDir(), "no-existe")
	for _, cmd := range []string{"check", "index"} {
		code, _, errOut := cliRun(t, cmd, "--root", noExiste)
		if code != 2 || errOut == "" {
			t.Fatalf("%s root inexistente: code=%d err=%q", cmd, code, errOut)
		}
	}
	archivo := filepath.Join(t.TempDir(), "root.txt")
	if err := os.WriteFile(archivo, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, cmd := range []string{"check", "index"} {
		code, _, errOut := cliRun(t, cmd, "--root", archivo)
		if code != 2 || errOut == "" {
			t.Fatalf("%s root archivo: code=%d err=%q", cmd, code, errOut)
		}
	}
}

func TestSalidaStreams(t *testing.T) {
	root := t.TempDir()
	cliWrite(t, root, "src/main.go", "package main\n\n//dicc:key DOM.SUB.CORE.X\n//dicc:desc Descripcion suficientemente larga\nfunc X() {}\n")
	code, out, errOut := cliRun(t, "check", "--root", root)
	if code != 1 || errOut != "" || !strings.Contains(out, "error D011") {
		t.Fatalf("check: code=%d out=%q err=%q", code, out, errOut)
	}
	code, out, errOut = cliRun(t, "check", "--root", filepath.Join(root, "no-existe"))
	if code != 2 || out != "" || errOut == "" {
		t.Fatalf("root inválido: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestHelpYVersion(t *testing.T) {
	for _, arg := range []string{"help", "-h", "--help"} {
		code, out, errOut := cliRun(t, arg)
		if code != 0 || !strings.Contains(out, "Usage: dicc") || errOut != "" {
			t.Errorf("%s: code=%d out=%q err=%q", arg, code, out, errOut)
		}
	}
	for _, arg := range []string{"version", "--version"} {
		code, out, errOut := cliRun(t, arg)
		campos := strings.Fields(out)
		if code != 0 || len(campos) != 2 || campos[0] != "dicc" || campos[1] == "" || errOut != "" {
			t.Errorf("%s: code=%d out=%q err=%q", arg, code, out, errOut)
		}
	}
	code, out, errOut := cliRun(t, "version", "extra")
	if code != 2 || out != "" || !strings.Contains(errOut, "argumento inesperado") {
		t.Errorf("version extra: code=%d out=%q err=%q", code, out, errOut)
	}
	for _, args := range [][]string{{"help", "extra"}, {"check", "--version"}} {
		code, _, _ := cliRun(t, args...)
		if code != 2 {
			t.Errorf("%v: code=%d, quería 2", args, code)
		}
	}
}

func TestFindLimit(t *testing.T) {
	root := t.TempDir()
	var src strings.Builder
	src.WriteString("package main\n\n")
	for i := 0; i < 4; i++ {
		fmt.Fprintf(&src, "//dicc:key DOM.SUB.CORE.K%d\n//dicc:desc alfa %d\nfunc K%d() {}\n\n", i, i, i)
	}
	cliWrite(t, root, "src/main.go", src.String())

	code, completo, errOut := cliRun(t, "find", "alfa", "--root", root)
	if code != 0 || errOut != "" || strings.Count(completo, "\n") != 4 {
		t.Fatalf("find sin límite: code=%d out=%q err=%q", code, completo, errOut)
	}

	code, out, errOut := cliRun(t, "find", "alfa", "--limit", "2", "--root", root)
	lineas := strings.SplitAfter(completo, "\n")
	if code != 0 || out != lineas[0]+lineas[1] || errOut != "mostrando 2 de 4 coincidencias\n" {
		t.Fatalf("limit 2: code=%d out=%q err=%q", code, out, errOut)
	}

	for _, n := range []string{"4", "9"} {
		code, out, errOut := cliRun(t, "find", "alfa", "--limit", n, "--root", root)
		if code != 0 || out != completo || errOut != "" {
			t.Errorf("limit %s: code=%d out=%q err=%q", n, code, out, errOut)
		}
	}

	for _, formato := range []string{"--json", "--toon", "--plain"} {
		code, out, errOut := cliRun(t, "find", "alfa", "--limit", "1", formato, "--root", root)
		if code != 0 || errOut != "mostrando 1 de 4 coincidencias\n" ||
			!strings.Contains(out, "DOM.SUB.CORE.K0") || strings.Contains(out, "DOM.SUB.CORE.K1") {
			t.Errorf("%s: code=%d out=%q err=%q", formato, code, out, errOut)
		}
	}

	invalidos := [][]string{
		{"find", "alfa", "--limit", "0", "--root", root},
		{"find", "alfa", "--limit", "-1", "--root", root},
		{"find", "alfa", "--limit", "x", "--root", root},
		{"find", "alfa", "--limit"},
		{"ls", "--limit", "2", "--root", root},
		{"get", "DOM.SUB.CORE.K0", "--limit", "2", "--root", root},
	}
	for _, args := range invalidos {
		code, _, _ := cliRun(t, args...)
		if code != 2 {
			t.Errorf("%v: code=%d, quería 2", args, code)
		}
	}
}
