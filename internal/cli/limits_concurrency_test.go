//go:build limits

package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Suite B — concurrencia in-process: index y consultas comparten raíz y cache.
// Se ejecuta con -race; el cache debe quedar siempre como JSON válido.
func TestLimitsConcurrenciaInProcess(t *testing.T) {
	root := cliCopyOK(t)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var fallos []string

	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			var out, errOut bytes.Buffer
			var code int
			if i%2 == 0 {
				code = Run([]string{"index", "--root", root}, &out, &errOut)
			} else {
				code = Run([]string{"ls", "--json", "--root", root}, &out, &errOut)
			}
			if code != 0 {
				mu.Lock()
				fallos = append(fallos, fmt.Sprintf("goroutine %d: exit %d, stderr %q", i, code, errOut.String()))
				mu.Unlock()
			}
			if i%2 == 1 && !json.Valid(out.Bytes()) {
				mu.Lock()
				fallos = append(fallos, fmt.Sprintf("goroutine %d: JSON inválido %q", i, out.String()))
				mu.Unlock()
			}
		}(i)
	}
	wg.Wait()
	if len(fallos) > 0 {
		t.Fatalf("fallos concurrentes: %v", fallos)
	}

	b, err := os.ReadFile(filepath.Join(root, ".dicc-cache", "model.json"))
	if err != nil {
		t.Fatal(err)
	}
	var cache struct {
		Files map[string]json.RawMessage `json:"files"`
	}
	if err := json.Unmarshal(b, &cache); err != nil {
		t.Fatalf("cache corrupto tras concurrencia: %v", err)
	}
	if len(cache.Files) != 4 {
		t.Fatalf("cache con %d archivos, quería 4", len(cache.Files))
	}
	if code, out, errOut := cliRun(t, "index", "--root", root); code != 0 {
		t.Fatalf("index final: code=%d out=%q err=%q", code, out, errOut)
	}

	got := cliTree(t, filepath.Join(root, "dicc"))
	want := cliTree(t, filepath.Join("..", "..", "testdata", "ok", "expected"))
	cliCompareTrees(t, got, want)
	for _, dir := range []string{filepath.Join(root, "dicc"), filepath.Join(root, ".dicc-cache")} {
		err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return nil
			}
			name := d.Name()
			if strings.HasPrefix(name, ".dicc-tmp-") ||
				(strings.HasPrefix(name, "model-") && strings.HasSuffix(name, ".tmp")) {
				return fmt.Errorf("temporal huérfano: %s", p)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
