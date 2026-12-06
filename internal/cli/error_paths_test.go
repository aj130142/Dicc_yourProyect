package cli

import (
	"bytes"
	"io"
	"testing"
)

// Invariante: los caminos de error de las capas de comando devuelven exit 2
// sin panic ni salida parcial en stdout.
func TestUnidadesCaminosDeError(t *testing.T) {
	root := cliCopyOK(t)
	casos := []struct {
		name string
		fn   func(stdout, stderr io.Writer) int
	}{
		{"runLs formato inválido", func(o, e io.Writer) int { return runLs(root, "xml", o, e) }},
		{"runFind formato inválido", func(o, e io.Writer) int { return runFind(root, "alfa", "xml", 0, o, e) }},
		{"runGet formato inválido", func(o, e io.Writer) int { return runGet(root, "DOM.SUB.CORE.ALFA", "xml", o, e) }},
		{"runLs root inválido", func(o, e io.Writer) int { return runLs(root+"-no", "plain", o, e) }},
		{"runFind root inválido", func(o, e io.Writer) int { return runFind(root+"-no", "x", "plain", 0, o, e) }},
		{"runGet root inválido", func(o, e io.Writer) int { return runGet(root+"-no", "DOM.SUB.CORE.ALFA", "plain", o, e) }},
		{"runPath root inválido", func(o, e io.Writer) int { return runPath(root+"-no", "DOM.SUB.CORE.ALFA", o, e) }},
		{"runKeys root inválido", func(o, e io.Writer) int { return runKeys(root+"-no", false, "", o, e) }},
		{"runIndex root inválido", func(o, e io.Writer) int { return runIndex(root+"-no", false, o, e) }},
		{"runCheck root inválido", func(o, e io.Writer) int { return runCheck(root+"-no", false, o, e) }},
		{"runStatus root inválido", func(o, e io.Writer) int { return runStatus(root+"-no", "", o, e) }},
	}
	for _, c := range casos {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := c.fn(&out, &errOut); code != 2 {
				t.Fatalf("code = %d, quería 2", code)
			}
			if out.Len() != 0 {
				t.Fatalf("stdout = %q, quería vacío", out.String())
			}
			if errOut.Len() == 0 {
				t.Fatal("stderr vacío, quería error")
			}
		})
	}
}

// Invariante: los helpers toleran nil y dicc/ como archivo.
func TestHelpersNilYArchivo(t *testing.T) {
	if d, s, c := taxonomyCounts(nil); d != 0 || s != 0 || c != 0 {
		t.Fatalf("taxonomyCounts(nil) = %d,%d,%d", d, s, c)
	}
	root := t.TempDir()
	cliWrite(t, root, "dicc", "no es un directorio")
	if n, err := countMD(root); n != 0 || err != nil {
		t.Fatalf("countMD(dicc archivo) = %d, %v", n, err)
	}
}
