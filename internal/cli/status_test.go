package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func statusMap(t *testing.T, args ...string) map[string]any {
	t.Helper()
	_, out, errOut := cliRun(t, append([]string{"status"}, args...)...)
	if strings.TrimSpace(out) == "" {
		t.Fatalf("status sin salida: err=%q", errOut)
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("JSON inválido: %v (%q)", err, out)
	}
	return m
}

func TestStatusSinConfigurar(t *testing.T) {
	root := t.TempDir()
	m := statusMap(t, "--json", "--root", root)
	if m["estado"] != "SIN CONFIGURAR" {
		t.Fatalf("estado = %v", m["estado"])
	}
	if len(m) != 9 {
		t.Fatalf("campos JSON = %d, quería 9", len(m))
	}
	if m["validacion"] != nil {
		t.Fatal("validacion debería ser null")
	}
	dt := m["dicc_toml"].(map[string]any)
	if dt["presente"] != false || dt["dominios"] != float64(0) ||
		dt["subdominios"] != float64(0) || dt["conceptos"] != float64(0) {
		t.Fatalf("dicc_toml = %+v", dt)
	}
	cache := m["cache"].(map[string]any)
	if cache["presente"] != false || cache["fresco"] != false {
		t.Fatalf("cache = %+v", cache)
	}

	code, out, errOut := cliRun(t, "status", "--root", root)
	if code != 1 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	for _, want := range []string{
		"dicc.toml     ❌ ausente",
		".dicc-cache/  ❌ ausente",
		"dicc/         ❌ ausente",
		"Validación:             n/a",
		"Estado: SIN CONFIGURAR",
		"Sugerencia: dicc init",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("falta %q en:\n%s", want, out)
		}
	}
}

func TestStatusCodigoSuelto(t *testing.T) {
	root := t.TempDir()
	cliWrite(t, root, "src/main.go", "package main\n\n//dicc:key DOM.SUB.CORE.ALFA\n//dicc:desc Desc\nfunc ALFA() {}\n")
	m := statusMap(t, "--json", "--root", root)
	if m["estado"] != "CÓDIGO SUELTO" || m["validacion"] != nil {
		t.Fatalf("JSON = %+v", m)
	}
	code, out, errOut := cliRun(t, "status", "--root", root)
	if code != 1 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "Estado: CÓDIGO SUELTO") ||
		!strings.Contains(out, "Sugerencia: dicc keys --tree y completar dicc.toml") {
		t.Fatalf("plain =\n%s", out)
	}
}

func TestStatusConErrores(t *testing.T) {
	root := cliCopyErrores(t, "D001")
	code, out, errOut := cliRun(t, "status", "--root", root)
	if code != 1 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if strings.Contains(out, "error D") {
		t.Fatalf("status imprimió diagnósticos:\n%s", out)
	}
	if !strings.Contains(out, "Estado: CON ERRORES") ||
		!strings.Contains(out, "Sugerencia: dicc check") {
		t.Fatalf("plain =\n%s", out)
	}
	if strings.Contains(out, "Validación:             n/a") {
		t.Fatal("con errores no debería ser n/a")
	}
}

func TestStatusTaxonomiaSola(t *testing.T) {
	root := t.TempDir()
	if code, _, _ := cliRun(t, "init", "--root", root); code != 0 {
		t.Fatal("init falló")
	}
	m := statusMap(t, "--json", "--root", root)
	if m["estado"] != "TAXONOMÍA SOLA" {
		t.Fatalf("estado = %v", m["estado"])
	}
	valid := m["validacion"].(map[string]any)
	if valid["errores"] != float64(0) || valid["warnings"] != float64(0) {
		t.Fatalf("validacion = %+v", valid)
	}
	code, out, errOut := cliRun(t, "status", "--root", root)
	if code != 1 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "dicc.toml     ✅ presente (0 dominios, 0 subdominios, 0 conceptos)") ||
		!strings.Contains(out, "Sugerencia: escribir //dicc:* en el código") {
		t.Fatalf("plain =\n%s", out)
	}
}

func TestStatusListo(t *testing.T) {
	root := cliCopyOK(t)
	m := statusMap(t, "--json", "--root", root)
	if m["estado"] != "LISTO PARA INDEXAR" {
		t.Fatalf("estado = %v", m["estado"])
	}
	diccDir := m["dicc_dir"].(map[string]any)
	if diccDir["presente"] != false || diccDir["archivos_md"] != float64(0) {
		t.Fatalf("dicc_dir = %+v", diccDir)
	}
	codigo := m["codigo"].(map[string]any)
	if codigo["archivos_go"] != float64(4) || codigo["con_directivas"] != float64(4) ||
		codigo["sin_directivas"] != float64(0) {
		t.Fatalf("codigo = %+v", codigo)
	}
	if m["claves"] != float64(15) || m["variables"] != float64(1) || m["assets"] != float64(1) {
		t.Fatalf("conteos = %+v", m)
	}
	code, out, errOut := cliRun(t, "status", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "dicc/         ❌ ausente") ||
		!strings.Contains(out, "Estado: LISTO PARA INDEXAR") ||
		!strings.Contains(out, "Sugerencia: dicc index") {
		t.Fatalf("plain =\n%s", out)
	}
}

func TestStatusDesactualizado(t *testing.T) {
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("index falló")
	}
	cliWrite(t, root, "dicc/DOM/SUB/CORE.md", "modificado\n")

	m := statusMap(t, "--json", "--root", root)
	if m["estado"] != "DESACTUALIZADO" {
		t.Fatalf("estado = %v", m["estado"])
	}
	code, out, errOut := cliRun(t, "status", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	if !strings.Contains(out, "Estado: DESACTUALIZADO") ||
		!strings.Contains(out, "Sugerencia: dicc index") {
		t.Fatalf("plain =\n%s", out)
	}
}

func TestStatusOperativoYLayout(t *testing.T) {
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("index falló")
	}
	code, out, errOut := cliRun(t, "status", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d err=%q", code, errOut)
	}
	want := "dicc.toml     ✅ presente (2 dominios, 3 subdominios, 4 conceptos)\n" +
		".dicc-cache/  ✅ presente, fresco\n" +
		"dicc/         ✅ presente (4 archivos .md)\n" +
		"\n" +
		"Código:\n" +
		"  archivos .go          4\n" +
		"  con directivas        4  (100%)\n" +
		"  sin directivas        0\n" +
		"\n" +
		"Claves:                 15\n" +
		"Variables:              1\n" +
		"Assets:                 1\n" +
		"\n" +
		"Validación:             0 errores, 0 warnings\n" +
		"\n" +
		"Estado: OPERATIVO\n"
	if out != want {
		t.Fatalf("layout = %q, quería %q", out, want)
	}
}

func TestStatusOrphan(t *testing.T) {
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("index falló")
	}
	cliWrite(t, root, "dicc/huerfano.md", "<!-- autogenerado por dicc; no editar a mano -->\nx\n")
	m := statusMap(t, "--json", "--root", root)
	if m["estado"] != "OPERATIVO" {
		t.Fatalf("estado = %v", m["estado"])
	}
	diccDir := m["dicc_dir"].(map[string]any)
	if diccDir["presente"] != true || diccDir["archivos_md"] != float64(5) {
		t.Fatalf("dicc_dir = %+v", diccDir)
	}
	valid := m["validacion"].(map[string]any)
	if valid["errores"] != float64(0) || valid["warnings"] != float64(1) {
		t.Fatalf("validacion = %+v", valid)
	}
}

func TestStatusJSONCompleto(t *testing.T) {
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("index falló")
	}
	m := statusMap(t, "--json", "--root", root)
	if len(m) != 9 {
		t.Fatalf("campos = %d", len(m))
	}
	for _, k := range []string{"estado", "dicc_toml", "cache", "dicc_dir", "codigo", "claves", "variables", "assets", "validacion"} {
		if _, ok := m[k]; !ok {
			t.Errorf("falta %q", k)
		}
	}
	if m["estado"] != "OPERATIVO" {
		t.Fatalf("estado = %v", m["estado"])
	}
	if m["claves"] != float64(15) || m["variables"] != float64(1) || m["assets"] != float64(1) {
		t.Fatalf("conteos = %+v", m)
	}
	valid := m["validacion"].(map[string]any)
	if valid["errores"] != float64(0) || valid["warnings"] != float64(0) {
		t.Fatalf("validacion = %+v", valid)
	}
	if m["dicc_toml"].(map[string]any)["dominios"] != float64(2) {
		t.Fatalf("toml = %+v", m["dicc_toml"])
	}
}

func TestStatusRootInvalido(t *testing.T) {
	code, out, errOut := cliRun(t, "status", "--root", filepath.Join(t.TempDir(), "no-existe"))
	if code != 2 || out != "" || errOut == "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestStatusFlagsInvalidos(t *testing.T) {
	root := t.TempDir()
	casos := [][]string{
		{"status", "--plain", "--root", root},
		{"status", "--toon", "--root", root},
		{"status", "--tree", "--root", root},
		{"status", "extra", "--root", root},
		{"status", "--no-cache", "--root", root},
	}
	for _, args := range casos {
		code, out, errOut := cliRun(t, args...)
		if code != 2 || out != "" || errOut == "" {
			t.Fatalf("%v: code=%d out=%q err=%q", args, code, out, errOut)
		}
	}
}

func TestStatusNoEscribe(t *testing.T) {
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("index falló")
	}
	antes := cliSnapshot(t, root)
	if code, _, _ := cliRun(t, "status", "--root", root); code != 0 {
		t.Fatal("status falló")
	}
	despues := cliSnapshot(t, root)
	if !reflect.DeepEqual(antes, despues) {
		t.Fatal("status modificó el root (fuera de cache)")
	}
}

func TestStatusCacheReadonly(t *testing.T) {
	root := cliCopyOK(t)
	if err := os.MkdirAll(filepath.Join(root, ".dicc-cache"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".dicc-cache", "model.json"), []byte("{corrupto"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := cliRun(t, "status", "--root", root)
	if code != 0 || errOut != "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
	if !strings.Contains(out, "Estado: LISTO PARA INDEXAR") {
		t.Fatalf("plain =\n%s", out)
	}
}

func TestStatusIOGeneradoNoLegible(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows no aplica permisos POSIX")
	}
	if os.Geteuid() == 0 {
		t.Skip("euid 0 ignora permisos")
	}
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("index falló")
	}
	f := filepath.Join(root, "dicc", "DOM", "SUB", "CORE.md")
	if err := os.Chmod(f, 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(f, 0o644)

	code, out, errOut := cliRun(t, "status", "--json", "--root", root)
	if code != 2 || out != "" || errOut == "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestStatusIODiccSubdirNoLegible(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows no aplica permisos POSIX")
	}
	if os.Geteuid() == 0 {
		t.Skip("euid 0 ignora permisos")
	}
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("index falló")
	}
	dir := filepath.Join(root, "dicc", "EXTRA")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)

	code, out, errOut := cliRun(t, "status", "--json", "--root", root)
	if code != 2 || out != "" || errOut == "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestStatusIOGeneradoEsDirectorio(t *testing.T) {
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("index falló")
	}
	f := filepath.Join(root, "dicc", "DOM", "SUB", "CORE.md")
	if err := os.Remove(f); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(f, 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := cliRun(t, "status", "--json", "--root", root)
	if code != 2 || out != "" || errOut == "" {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}

func TestStatusGeneradoAusenteSigueDesactualizado(t *testing.T) {
	root := cliCopyOK(t)
	if code, _, _ := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatal("index falló")
	}
	f := filepath.Join(root, "dicc", "DOM", "SUB", "CORE.md")
	if err := os.Remove(f); err != nil {
		t.Fatal(err)
	}
	m := statusMap(t, "--json", "--root", root)
	if m["estado"] != "DESACTUALIZADO" {
		t.Fatalf("estado = %v", m["estado"])
	}
	code, out, errOut := cliRun(t, "status", "--root", root)
	if code != 0 || errOut != "" || !strings.Contains(out, "Estado: DESACTUALIZADO") {
		t.Fatalf("code=%d out=%q err=%q", code, out, errOut)
	}
}
