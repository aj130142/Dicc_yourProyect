//go:build limits && !windows

package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func skipSinPermisos(t *testing.T) {
	t.Helper()
	if os.Geteuid() == 0 {
		t.Skip("permisos POSIX no aplican como root")
	}
}

func permisosTemporales(t *testing.T, p string, modo os.FileMode) {
	t.Helper()
	info, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, modo); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(p, info.Mode()) })
}

// Suite B — raíz de solo lectura: index falla controlado (exit 2) sin dejar
// dicc/ parcial.
func TestLimitsIndexRootSoloLectura(t *testing.T) {
	skipSinPermisos(t)
	root := cliCopyOK(t)
	permisosTemporales(t, root, 0o555)

	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 2 || errOut == "" {
		t.Fatalf("code=%d out=%q err=%q, quería exit 2 con stderr", code, out, errOut)
	}
	if cliExists(t, filepath.Join(root, "dicc")) {
		t.Fatal("index dejó dicc/ parcial en raíz de solo lectura")
	}
}

// Suite B — init en raíz de solo lectura: exit 2 y sin dicc.toml.
func TestLimitsInitRootSoloLectura(t *testing.T) {
	skipSinPermisos(t)
	root := t.TempDir()
	permisosTemporales(t, root, 0o555)

	code, out, errOut := cliRun(t, "init", "--root", root)
	if code != 2 || errOut == "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if cliExists(t, filepath.Join(root, "dicc.toml")) {
		t.Fatal("init creó dicc.toml sin permisos")
	}
}

// Suite B — dicc.toml ilegible: exit 2, error claro.
func TestLimitsCheckTomlSinPermisos(t *testing.T) {
	skipSinPermisos(t)
	root := cliCopyOK(t)
	permisosTemporales(t, filepath.Join(root, "dicc.toml"), 0)

	code, _, errOut := cliRun(t, "check", "--root", root)
	if code != 2 || errOut == "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
}

// Suite B — cache ilegible: D110, reconstrucción y exit 0.
func TestLimitsCheckCacheSinPermisos(t *testing.T) {
	skipSinPermisos(t)
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("index previo falló")
	}
	permisosTemporales(t, filepath.Join(root, ".dicc-cache", "model.json"), 0)

	code, out, errOut := cliRun(t, "check", "--root", root)
	if code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "D110") {
		t.Fatalf("sin D110: %q", out)
	}
}

// Suite B — .dicc-cache como archivo regular: D110 y comandos operativos.
func TestLimitsCacheEsArchivo(t *testing.T) {
	root := cliCopyOK(t)
	cliWrite(t, root, ".dicc-cache", "no soy un directorio")

	code, out, errOut := cliRun(t, "check", "--root", root)
	if code != 0 {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "D110") {
		t.Fatalf("sin D110: %q", out)
	}
}

// Suite B — dicc/ como archivo regular: index falla controlado (exit 2) y no
// toca el archivo.
func TestLimitsDiccEsArchivo(t *testing.T) {
	root := cliCopyOK(t)
	cliWrite(t, root, "dicc", "contenido previo")

	code, _, errOut := cliRun(t, "index", "--root", root)
	if code != 2 || errOut == "" {
		t.Fatalf("code=%d err=%q, quería exit 2", code, errOut)
	}
	b, err := os.ReadFile(filepath.Join(root, "dicc"))
	if err != nil || string(b) != "contenido previo" {
		t.Fatalf("archivo dicc alterado: %q %v", b, err)
	}
}

// Suite B — escritura interrumpida simulada: un temporal huérfano no corrompe
// el siguiente index.
func TestLimitsIndexTmpHuerfano(t *testing.T) {
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("primer index falló")
	}
	cliWrite(t, root, "dicc/.dicc-tmp-viejo", "resto de una escritura interrumpida")

	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.HasSuffix(out, "dicc/: 0 escritos, 4 sin cambios\n") {
		t.Fatalf("stdout = %q", out)
	}
	if !cliExists(t, filepath.Join(root, "dicc", ".dicc-tmp-viejo")) {
		t.Fatal("el temporal huérfano desapareció (comportamiento no documentado)")
	}
}

// Suite B — cache corrupta: D110, reconstrucción y dicc/ idéntico byte a byte.
func TestLimitsCacheCorruptaReconstruye(t *testing.T) {
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("primer index falló")
	}
	antes := cliTree(t, filepath.Join(root, "dicc"))

	cliWrite(t, root, ".dicc-cache/model.json", "{corrupto")
	code, out, errOut := cliRun(t, "index", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.Contains(out, "D110") {
		t.Fatalf("sin D110: %q", out)
	}
	if !strings.HasSuffix(out, "dicc/: 0 escritos, 4 sin cambios\n") {
		t.Fatalf("stdout = %q", out)
	}
	despues := cliTree(t, filepath.Join(root, "dicc"))
	cliCompareTrees(t, despues, antes)

	b, err := os.ReadFile(filepath.Join(root, ".dicc-cache", "model.json"))
	if err != nil {
		t.Fatal(err)
	}
	var v map[string]any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("cache no quedó como JSON válido: %v", err)
	}
}

// Suite B — destino existente con contenido viejo en directorio no escribible:
// el fallo de escritura es controlado (exit 2) y no hay panic.
func TestLimitsWriteGeneratedSinPermisosEnDestino(t *testing.T) {
	skipSinPermisos(t)
	root := cliCopyOK(t)
	dir := filepath.Join(root, "dicc", "DOM", "SUB")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "CORE.md"), []byte("viejo"), 0o644); err != nil {
		t.Fatal(err)
	}
	permisosTemporales(t, dir, 0o555)

	code, _, errOut := cliRun(t, "index", "--root", root)
	if code != 2 || errOut == "" {
		t.Fatalf("code=%d err=%q, quería exit 2", code, errOut)
	}
}

// Suite B — una consulta que no puede guardar cache sigue funcionando y no
// contamina stderr.
func TestLimitsQueryCacheNoEscribible(t *testing.T) {
	skipSinPermisos(t)
	root := cliCopyOK(t)
	cacheDir := filepath.Join(root, ".dicc-cache")
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		t.Fatal(err)
	}
	permisosTemporales(t, cacheDir, 0o555)

	code, out, errOut := cliRun(t, "ls", "--root", root)
	if code != 0 || errOut != "" || out == "" {
		t.Fatalf("ls: code=%d out=%q err=%q", code, out, errOut)
	}
}

// Suite B — status con dicc/ ilegible: exit 2 con error claro.
func TestLimitsStatusCountMDIlegible(t *testing.T) {
	skipSinPermisos(t)
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("index previo falló")
	}
	permisosTemporales(t, filepath.Join(root, "dicc", "DOM", "SUB"), 0)

	code, _, errOut := cliRun(t, "status", "--root", root)
	if code != 2 || errOut == "" {
		t.Fatalf("code=%d err=%q, quería exit 2", code, errOut)
	}
}
