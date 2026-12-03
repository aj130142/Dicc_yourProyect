package index

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestScanRootSymlinkRechazado(t *testing.T) {
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	if _, err := ScanFiles(link); err == nil {
		t.Fatal("ScanFiles aceptó un root symlink")
	}
}

func TestScanRootConSymlinkIntermedio(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(real, "a.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	linkParent := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(base, linkParent); err != nil {
		t.Skipf("symlink: %v", err)
	}
	root := filepath.Join(linkParent, "real")
	got, err := ScanFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"a.go"}) {
		t.Fatalf("ScanFiles = %v, quería [a.go]", got)
	}
}

func TestScanRootSymlinkTrailingSlashRechazado(t *testing.T) {
	real := t.TempDir()
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	for _, sufijo := range []string{"/", "/.", "//", "/./"} {
		if _, err := ScanFiles(link + sufijo); err == nil {
			t.Fatalf("ScanFiles aceptó %s", link+sufijo)
		}
	}
}

func TestScanRootDotDotRechazado(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(base, "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	for _, root := range []string{link + "/..", link + "/../otro", base + "/sub/.."} {
		if _, err := ScanFiles(root); err == nil {
			t.Fatalf("ScanFiles aceptó %s", root)
		}
	}
}

func TestScanRootVacio(t *testing.T) {
	if _, err := ScanFiles(""); err == nil {
		t.Fatal("ScanFiles aceptó root vacío")
	}
}

func TestScanRootIntermedioVariantes(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.MkdirAll(real, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(real, "a.go"), []byte("package main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	linkParent := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(base, linkParent); err != nil {
		t.Skipf("symlink: %v", err)
	}
	for _, sufijo := range []string{"", "/", "/.", "//"} {
		got, err := ScanFiles(linkParent + "/real" + sufijo)
		if err != nil {
			t.Fatalf("ScanFiles %s: %v", sufijo, err)
		}
		if !reflect.DeepEqual(got, []string{"a.go"}) {
			t.Fatalf("ScanFiles %s = %v, quería [a.go]", sufijo, got)
		}
	}
}

func TestLoadCheckRootSymlinkRechazado(t *testing.T) {
	real := filepath.Join("..", "..", "testdata", "ok")
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		t.Skipf("symlink: %v", err)
	}
	for _, root := range []string{link, link + "/", link + "/."} {
		if _, err := Load(root, Options{NoCache: true}); err == nil {
			t.Fatalf("Load aceptó %s", root)
		}
		if _, err := Check(root, Options{NoCache: true}); err == nil {
			t.Fatalf("Check aceptó %s", root)
		}
	}
}
