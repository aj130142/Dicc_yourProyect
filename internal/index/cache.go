package index

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	cacheParserVersion = 2
	cacheDir           = ".dicc-cache"
	cacheFile          = "model.json"
)

// Cache es el cache incremental de ParseFile.
type Cache struct {
	ParserVersion int                   `json:"parser_version"`
	SavedAt       int64                 `json:"saved_at"`
	Files         map[string]*FileModel `json:"files"`

	present   bool
	versionOK bool
	pruned    bool
	dirty     bool
}

// LoadCache lee .dicc-cache/model.json. Un cache ilegible o inválido produce D110.
func LoadCache(root string) (*Cache, []Diagnostic) {
	c := &Cache{Files: map[string]*FileModel{}}
	path := filepath.Join(root, cacheDir, cacheFile)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		c.dirty = true
		return c, []Diagnostic{diagD110(err)}
	}
	if err := json.Unmarshal(data, c); err != nil {
		c.Files = map[string]*FileModel{}
		c.dirty = true
		return c, []Diagnostic{diagD110(err)}
	}
	if c.Files == nil {
		c.Files = map[string]*FileModel{}
	}
	if c.ParserVersion != cacheParserVersion {
		c.Files = map[string]*FileModel{}
		c.present = true
		c.dirty = true
		return c, nil
	}
	c.present = true
	c.versionOK = true
	return c, nil
}

// Lookup devuelve un FileModel fresco. No parsea: si el stat no alcanza, hashea
// el contenido con read.
func (c *Cache) Lookup(rel string, fi os.FileInfo, read func() ([]byte, error)) (*FileModel, bool) {
	if c == nil || fi == nil || read == nil {
		return nil, false
	}
	fm := c.Files[rel]
	if fm == nil {
		return nil, false
	}
	mtime := fi.ModTime().UnixNano()
	size := fi.Size()
	const dosSegundos = int64(2 * time.Second)
	if c.SavedAt > dosSegundos && fm.MTime > 0 &&
		fm.Size == size && fm.MTime == mtime &&
		fm.MTime < c.SavedAt-dosSegundos {
		return fm, true
	}

	data, err := read()
	if err != nil {
		return nil, false
	}
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != fm.Hash {
		return nil, false
	}
	// Persistir saved_at/mtime tras hashear: si no, la ventana anti-carrera
	// obligaría a hashear en cada corrida.
	c.dirty = true
	fm.MTime = mtime
	fm.Size = size
	return fm, true
}

// Put guarda un modelo por ruta relativa.
func (c *Cache) Put(rel string, fm *FileModel) {
	if c == nil || fm == nil {
		return
	}
	if c.Files == nil {
		c.Files = map[string]*FileModel{}
	}
	c.Files[rel] = fm
	c.dirty = true
}

// Prune descarta los modelos que ya no corresponden al escaneo actual.
func (c *Cache) Prune(present []string) {
	if c == nil {
		return
	}
	keep := make(map[string]bool, len(present))
	for _, rel := range present {
		keep[rel] = true
	}
	for rel := range c.Files {
		if !keep[rel] {
			delete(c.Files, rel)
			c.pruned = true
			c.dirty = true
		}
	}
}

// Save escribe el cache de forma atómica. Un fallo nunca debe hacer fallar el comando.
func (c *Cache) Save(root string) error {
	if c == nil {
		return fmt.Errorf("cache nil")
	}
	dir := filepath.Join(root, cacheDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	c.ParserVersion = cacheParserVersion
	c.SavedAt = time.Now().UnixNano()
	if c.Files == nil {
		c.Files = map[string]*FileModel{}
	}
	data, err := json.Marshal(c)
	if err != nil {
		return err
	}

	tmp, err := os.CreateTemp(dir, "model-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	limpiar := func() {
		tmp.Close()
		os.Remove(tmpName)
	}
	if err := tmp.Chmod(0o644); err != nil {
		limpiar()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		limpiar()
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, filepath.Join(dir, cacheFile)); err != nil {
		os.Remove(tmpName)
		return err
	}
	c.dirty = false
	return nil
}

func diagD110(err error) Diagnostic {
	return Diagnostic{
		Code:     "D110",
		Severity: Warning,
		File:     cacheDir + "/" + cacheFile,
		Message:  "cache ilegible, se reconstruye: " + err.Error(),
	}
}
