package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitSymlinkRotoNoEscribe(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "target.txt")
	if err := os.Symlink(target, filepath.Join(root, "dicc.toml")); err != nil {
		t.Skipf("symlink: %v", err)
	}
	code, out, errOut := cliRun(t, "init", "--root", root)
	if code != 0 || errOut != "" || !strings.Contains(out, "ya existe") {
		t.Fatalf("init symlink roto: code=%d out=%q err=%q", code, out, errOut)
	}
	if cliExists(t, target) {
		t.Fatal("init siguió el symlink y creó el destino")
	}
}

func TestInitSymlinkDirectorioNoToca(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "destino")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(dir, filepath.Join(root, "dicc.toml")); err != nil {
		t.Skipf("symlink: %v", err)
	}
	code, out, errOut := cliRun(t, "init", "--root", root)
	if code != 0 || errOut != "" || !strings.Contains(out, "ya existe") {
		t.Fatalf("init symlink a dir: code=%d out=%q err=%q", code, out, errOut)
	}
	if cliExists(t, filepath.Join(dir, "dicc.toml")) {
		t.Fatal("init escribió en el destino del symlink")
	}
}

func TestRootSymlinkFinalRechazado(t *testing.T) {
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	for _, cmd := range []string{"init", "check", "index"} {
		code, out, errOut := cliRun(t, cmd, "--root", link)
		if code != 2 || out != "" || errOut == "" {
			t.Fatalf("%s root symlink: code=%d out=%q err=%q", cmd, code, out, errOut)
		}
	}
	if cliExists(t, filepath.Join(real, "dicc.toml")) {
		t.Fatal("init escribió en el destino del symlink")
	}
}

func TestRootSymlinkIntermedioAceptado(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	linkParent := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(base, linkParent); err != nil {
		t.Skipf("symlink: %v", err)
	}
	root := filepath.Join(linkParent, "real")
	code, out, errOut := cliRun(t, "check", "--root", root)
	if code != 1 || errOut != "" || !strings.Contains(out, "D011") {
		t.Fatalf("check root con symlink intermedio: code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestRootSymlinkTrailingSlashRechazado(t *testing.T) {
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	for _, sufijo := range []string{"/", "/.", "//", "/./"} {
		root := link + sufijo
		for _, cmd := range []string{"init", "check", "index"} {
			code, out, errOut := cliRun(t, cmd, "--root", root)
			if code != 2 || out != "" || errOut == "" {
				t.Fatalf("%s %s: code=%d out=%q err=%q", cmd, root, code, out, errOut)
			}
		}
	}
	if cliExists(t, filepath.Join(real, "dicc.toml")) || cliExists(t, filepath.Join(real, "dicc")) {
		t.Fatal("el bypass del symlink escribió en el destino")
	}
}

func TestRootDotDotRechazado(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	raices := []string{link + "/..", link + "/../otro", base + "/sub/.."}
	for _, root := range raices {
		for _, cmd := range []string{"init", "check", "index"} {
			code, out, errOut := cliRun(t, cmd, "--root", root)
			if code != 2 || out != "" || errOut == "" {
				t.Fatalf("%s %s: code=%d out=%q err=%q", cmd, root, code, out, errOut)
			}
		}
	}
	if cliExists(t, filepath.Join(base, "dicc.toml")) {
		t.Fatal("link/.. escribió en el padre del destino")
	}
}

func TestRootSymlinkIntermedioVariantes(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	linkParent := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(base, linkParent); err != nil {
		t.Skipf("symlink: %v", err)
	}
	if code, out, errOut := cliRun(t, "init", "--root", linkParent+"/real"); code != 0 || errOut != "" || !strings.Contains(out, "creado") {
		t.Fatalf("init intermedio: code=%d out=%q err=%q", code, out, errOut)
	}
	for _, sufijo := range []string{"", "/", "/.", "//"} {
		root := linkParent + "/real" + sufijo
		code, out, errOut := cliRun(t, "check", "--root", root)
		if code != 0 || errOut != "" || !strings.Contains(out, "0 errores, 0 warnings") {
			t.Fatalf("check %s: code=%d out=%q err=%q", root, code, out, errOut)
		}
	}
	if !cliExists(t, filepath.Join(real, "dicc.toml")) {
		t.Fatal("no se creó en el destino real")
	}
}
