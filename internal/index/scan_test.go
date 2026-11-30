package index

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestScanExclusiones(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	write("main.go", "package main\n")
	write("util_test.go", "package main\n")
	write("README.md", "# nada\n")
	write(".hidden/h.go", "package h\n")
	write("_priv/p.go", "package p\n")
	write("vendor/v.go", "package v\n")
	write("testdata/t.go", "package t\n")
	write("node_modules/nm.go", "package nm\n")
	write("dicc/gen/x.go", "package gen\n")
	write("sub/foo.go", "package sub\n")
	write("sub/bar_test.go", "package sub\n")
	write("sub/dicc/y.go", "package dicc\n")

	if err := os.Symlink("main.go", filepath.Join(root, "zz.go")); err != nil {
		t.Skipf("no se pudo crear symlink de archivo: %v", err)
	}
	if err := os.Symlink("sub", filepath.Join(root, "linkdir")); err != nil {
		t.Skipf("no se pudo crear symlink de directorio: %v", err)
	}

	got, err := ScanFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"main.go", "sub/dicc/y.go", "sub/foo.go"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ScanFiles = %v, quería %v", got, want)
	}
}

func TestScanRootInvalido(t *testing.T) {
	if _, err := ScanFiles(filepath.Join(t.TempDir(), "no-existe")); err == nil {
		t.Fatal("root inexistente no dio error")
	}
	f := filepath.Join(t.TempDir(), "archivo.txt")
	if err := os.WriteFile(f, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ScanFiles(f); err == nil {
		t.Fatal("root que no es directorio no dio error")
	}
}

func TestScanRaizEnTestdata(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "testdata")
	if err := os.MkdirAll(filepath.Join(root, "vendor"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ScanFiles(root)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a.go"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("ScanFiles = %v, quería %v", got, want)
	}
}
