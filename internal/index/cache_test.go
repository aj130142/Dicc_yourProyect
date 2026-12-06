package index

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"
)

func cachePath(root string) string {
	return filepath.Join(root, cacheDir, cacheFile)
}

func copiarProyectoCache(t *testing.T) string {
	t.Helper()
	dst := t.TempDir()
	copyTree(t, filepath.Join("..", "..", "testdata", "cache", "proyecto"), dst)
	return dst
}

func TestLoadCacheAusente(t *testing.T) {
	c, ds := LoadCache(t.TempDir())
	if len(ds) != 0 || c.present || c.versionOK || len(c.Files) != 0 {
		t.Fatalf("cache ausente: %+v / %v", c, ds)
	}
}

func TestLoadCacheCorrupto(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, cacheDir), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cachePath(root), []byte("{corrupto"), 0o644); err != nil {
		t.Fatal(err)
	}
	c, ds := LoadCache(root)
	if c.present || len(c.Files) != 0 {
		t.Fatalf("cache = %+v", c)
	}
	if len(ds) != 1 || ds[0].Code != "D110" || ds[0].Severity != Warning ||
		ds[0].File != ".dicc-cache/model.json" || ds[0].Line != 0 {
		t.Fatalf("D110 = %+v", ds)
	}
}

func TestLoadCacheVersion(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, cacheDir), 0o755); err != nil {
		t.Fatal(err)
	}
	data := `{"parser_version":999,"saved_at":0,"files":{"a.go":{"Path":"a.go","Hash":"h"}}}`
	if err := os.WriteFile(cachePath(root), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	c, ds := LoadCache(root)
	if len(ds) != 0 {
		t.Fatalf("diagnósticos = %v, quería ninguno", ds)
	}
	if !c.present || c.versionOK || len(c.Files) != 0 {
		t.Fatalf("cache versión = %+v", c)
	}
}

func TestLookup(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "a.go")
	contenido := []byte("package main\n")
	if err := os.WriteFile(p, contenido, 0o644); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(contenido)
	fm := &FileModel{
		Path:  "a.go",
		Hash:  hex.EncodeToString(sum[:]),
		Size:  fi.Size(),
		MTime: fi.ModTime().UnixNano(),
	}

	// Stat fresco: no debe llamar a read.
	fresco := &Cache{
		Files:   map[string]*FileModel{"a.go": fm},
		SavedAt: time.Now().Add(time.Hour).UnixNano(),
	}
	llamado := false
	read := func() ([]byte, error) {
		llamado = true
		return contenido, nil
	}
	if got, ok := fresco.Lookup("a.go", fi, read); !ok || got != fm || llamado {
		t.Fatalf("stat fresco: ok=%v llamado=%v", ok, llamado)
	}

	// MTime no anterior a saved_at-2s: debe hashear y aceptar.
	viejo := &Cache{
		Files:   map[string]*FileModel{"a.go": fm},
		SavedAt: time.Now().Add(-time.Hour).UnixNano(),
	}
	llamado = false
	if _, ok := viejo.Lookup("a.go", fi, func() ([]byte, error) {
		llamado = true
		return contenido, nil
	}); !ok || !llamado {
		t.Fatalf("hash fresco: ok=%v llamado=%v", ok, llamado)
	}

	// Hash distinto.
	otro := &Cache{
		Files:   map[string]*FileModel{"a.go": &FileModel{Hash: "distinto"}},
		SavedAt: time.Now().Add(-time.Hour).UnixNano(),
	}
	if _, ok := otro.Lookup("a.go", fi, func() ([]byte, error) { return contenido, nil }); ok {
		t.Fatal("aceptó hash distinto")
	}

	// Error de lectura, entrada ausente y argumentos nil.
	if _, ok := viejo.Lookup("a.go", fi, func() ([]byte, error) { return nil, fmt.Errorf("x") }); ok {
		t.Fatal("aceptó read con error")
	}
	if _, ok := viejo.Lookup("b.go", fi, read); ok {
		t.Fatal("aceptó entrada ausente")
	}
	if _, ok := viejo.Lookup("a.go", nil, read); ok {
		t.Fatal("aceptó fi nil")
	}
}

func TestLookupSavedAtInvalidos(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "a.go")
	contenido := []byte("package main\n")
	if err := os.WriteFile(p, contenido, 0o644); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(p)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(contenido)
	hash := hex.EncodeToString(sum[:])

	const dosSegundos = int64(2 * time.Second)
	minInt64 := int64(-1 << 63)
	for _, saved := range []int64{minInt64, -1, 0, 1, dosSegundos, dosSegundos + 1} {
		c := &Cache{
			Files: map[string]*FileModel{"a.go": {
				Path:  "a.go",
				Hash:  hash,
				Size:  fi.Size(),
				MTime: fi.ModTime().UnixNano(),
			}},
			SavedAt: saved,
		}
		llamado := false
		if _, ok := c.Lookup("a.go", fi, func() ([]byte, error) {
			llamado = true
			return contenido, nil
		}); !ok || !llamado {
			t.Fatalf("saved_at=%d: ok=%v read=%v, quería hash fresco", saved, ok, llamado)
		}
	}

	normal := time.Now().Add(time.Hour).UnixNano()
	for _, mt := range []int64{0, -1} {
		c := &Cache{
			Files: map[string]*FileModel{"a.go": {
				Path:  "a.go",
				Hash:  hash,
				Size:  fi.Size(),
				MTime: mt,
			}},
			SavedAt: normal,
		}
		llamado := false
		if _, ok := c.Lookup("a.go", fi, func() ([]byte, error) {
			llamado = true
			return contenido, nil
		}); !ok || !llamado {
			t.Fatalf("mtime=%d: ok=%v read=%v, quería hash fresco", mt, ok, llamado)
		}
	}

	mal := &Cache{
		Files: map[string]*FileModel{"a.go": {
			Path:  "a.go",
			Hash:  "incorrecto",
			Size:  fi.Size(),
			MTime: fi.ModTime().UnixNano(),
		}},
		SavedAt: normal,
	}
	llamado := false
	if _, ok := mal.Lookup("a.go", fi, func() ([]byte, error) {
		llamado = true
		return contenido, nil
	}); !ok || llamado {
		t.Fatal("stat fresco debe confiar sin read, incluso con hash incorrecto")
	}

	mal.SavedAt = 0
	if _, ok := mal.Lookup("a.go", fi, func() ([]byte, error) { return contenido, nil }); ok {
		t.Fatal("aceptó hash incorrecto tras forzar hash")
	}
}

func TestCacheSaveAtomico(t *testing.T) {
	root := t.TempDir()
	c := &Cache{Files: map[string]*FileModel{
		"a.go": {Path: "a.go", Hash: "h", Size: 2, MTime: 1},
	}}
	if err := c.Save(root); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(cachePath(root))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o644 {
		t.Errorf("modo = %o", info.Mode().Perm())
	}
	data, err := os.ReadFile(cachePath(root))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"parser_version", "saved_at", "files"} {
		if _, ok := raw[k]; !ok {
			t.Errorf("falta %q en el JSON", k)
		}
	}
	if raw["parser_version"].(float64) != cacheParserVersion {
		t.Errorf("parser_version = %v", raw["parser_version"])
	}
	ents, err := os.ReadDir(filepath.Join(root, cacheDir))
	if err != nil {
		t.Fatal(err)
	}
	if len(ents) != 1 || ents[0].Name() != cacheFile {
		t.Errorf("entradas de cache = %v", ents)
	}
}

func TestCachePrimeraYSegunda(t *testing.T) {
	root := copiarProyectoCache(t)
	r1, err := Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r1.CachePresent || r1.CacheFresh {
		t.Fatalf("primera: present=%v fresh=%v", r1.CachePresent, r1.CacheFresh)
	}
	if _, err := os.Stat(cachePath(root)); err != nil {
		t.Fatalf("no se creó cache: %v", err)
	}
	r2, err := Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !r2.CachePresent || !r2.CacheFresh {
		t.Fatalf("segunda: present=%v fresh=%v", r2.CachePresent, r2.CacheFresh)
	}
	if len(r2.Project.Keys) != 1 {
		t.Errorf("keys = %d", len(r2.Project.Keys))
	}
}

func TestCacheNoReescribeSinCambios(t *testing.T) {
	root := copiarProyectoCache(t)
	viejos := time.Now().Add(-time.Hour)
	for _, rel := range []string{"src/a.go", "src/b.go"} {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.Chtimes(p, viejos, viejos); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := Load(root, Options{}); err != nil {
		t.Fatal(err)
	}
	antes, err := os.ReadFile(cachePath(root))
	if err != nil {
		t.Fatal(err)
	}

	r, err := Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !r.CachePresent || !r.CacheFresh {
		t.Fatalf("estados: present=%v fresh=%v", r.CachePresent, r.CacheFresh)
	}
	despues, err := os.ReadFile(cachePath(root))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(antes, despues) {
		t.Fatal("la cache se reescribió sin cambios")
	}
}

func TestCacheReescribeTrasCambio(t *testing.T) {
	root := copiarProyectoCache(t)
	if _, err := Load(root, Options{}); err != nil {
		t.Fatal(err)
	}
	antes, err := os.ReadFile(cachePath(root))
	if err != nil {
		t.Fatal(err)
	}

	nuevo := "package main\n\n//dicc:key DOM.SUB.CORE.X\n//dicc:desc Descripcion nueva suficientemente larga\nfunc X() {}\n"
	if err := os.WriteFile(filepath.Join(root, "src", "a.go"), []byte(nuevo), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r.CacheFresh {
		t.Fatal("fresh tras cambiar el contenido")
	}
	despues, err := os.ReadFile(cachePath(root))
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(antes, despues) {
		t.Fatal("la cache no se reescribió tras el cambio")
	}
}

func TestCacheMtimeSinContenido(t *testing.T) {
	root := copiarProyectoCache(t)
	if _, err := Load(root, Options{}); err != nil {
		t.Fatal(err)
	}
	a := filepath.Join(root, "src", "a.go")
	nuevo := time.Now().Add(2 * time.Second)
	if err := os.Chtimes(a, nuevo, nuevo); err != nil {
		t.Fatal(err)
	}
	r, err := Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !r.CachePresent || !r.CacheFresh {
		t.Fatalf("present=%v fresh=%v", r.CachePresent, r.CacheFresh)
	}
}

func TestCacheInvalidaVersion(t *testing.T) {
	root := copiarProyectoCache(t)
	if _, err := Load(root, Options{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(cachePath(root))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	raw["parser_version"] = 999
	data, err = json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cachePath(root), data, 0o644); err != nil {
		t.Fatal(err)
	}

	r, err := Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !r.CachePresent || r.CacheFresh {
		t.Fatalf("present=%v fresh=%v", r.CachePresent, r.CacheFresh)
	}
	for _, d := range r.Diagnostics {
		if d.Code == "D110" {
			t.Fatalf("D110 inesperado por version: %+v", d)
		}
	}
}

func TestCacheInvalidaArchivos(t *testing.T) {
	root := copiarProyectoCache(t)
	if _, err := Load(root, Options{}); err != nil {
		t.Fatal(err)
	}
	nuevo := "package main\n\n//dicc:key DOM.SUB.CORE.Y\n//dicc:desc Descripcion suficientemente larga\nfunc Y() {}\n"
	if err := os.WriteFile(filepath.Join(root, "src", "c.go"), []byte(nuevo), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r.CacheFresh {
		t.Fatal("fresh tras agregar archivo")
	}
	if _, ok := r.Project.Keys["DOM.SUB.CORE.Y"]; !ok {
		t.Fatal("no se parseó el archivo nuevo")
	}

	if err := os.Remove(filepath.Join(root, "src", "b.go")); err != nil {
		t.Fatal(err)
	}
	r, err = Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r.CacheFresh {
		t.Fatal("fresh tras quitar archivo")
	}
	c, _ := LoadCache(root)
	if _, ok := c.Files["src/b.go"]; ok {
		t.Fatal("el cache conserva el archivo eliminado")
	}
}

func TestCacheInvalidaContenido(t *testing.T) {
	root := copiarProyectoCache(t)
	if _, err := Load(root, Options{}); err != nil {
		t.Fatal(err)
	}
	nuevo := "package main\n\n//dicc:key DOM.SUB.CORE.X\n//dicc:desc Descripcion nueva suficientemente larga\nfunc X() {}\n"
	if err := os.WriteFile(filepath.Join(root, "src", "a.go"), []byte(nuevo), 0o644); err != nil {
		t.Fatal(err)
	}
	r, err := Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r.CacheFresh {
		t.Fatal("fresh tras cambiar contenido")
	}
	if got := r.Project.Keys["DOM.SUB.CORE.X"].Desc; got != "Descripcion nueva suficientemente larga" {
		t.Fatalf("desc = %q", got)
	}
}

func TestCacheConservaDiagnosticos(t *testing.T) {
	root := t.TempDir()
	escribirArchivos(t, root, map[string]string{
		"dicc.toml":   "",
		"src/main.go": "package main\n\n//dicc:key\n",
	})
	r1, err := Check(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := codes(r1.Diagnostics); !reflect.DeepEqual(got, []string{"D005"}) {
		t.Fatalf("primera: %v", got)
	}
	r2, err := Check(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := codes(r2.Diagnostics); !reflect.DeepEqual(got, []string{"D005"}) {
		t.Fatalf("segunda: %v", got)
	}
}

func TestCacheAssetBorrado(t *testing.T) {
	root := copiarProyectoCache(t)
	r1, err := Check(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := codes(r1.Diagnostics); len(got) != 0 {
		t.Fatalf("primera: %v", got)
	}
	if err := os.Remove(filepath.Join(root, "src", "assets", "logo.txt")); err != nil {
		t.Fatal(err)
	}
	r2, err := Check(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := codes(r2.Diagnostics); !reflect.DeepEqual(got, []string{"D010"}) {
		t.Fatalf("segunda: %v", got)
	}
}

func TestCacheD110Reconstruye(t *testing.T) {
	root := t.TempDir()
	copyTree(t, filepath.Join("..", "..", "testdata", "errores", "D110"), root)
	r1, err := Check(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if got := codes(r1.Diagnostics); !reflect.DeepEqual(got, []string{"D110"}) {
		t.Fatalf("primera: %v", got)
	}
	if r1.CachePresent || r1.CacheFresh {
		t.Fatalf("estados: present=%v fresh=%v", r1.CachePresent, r1.CacheFresh)
	}
	r2, err := Check(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range r2.Diagnostics {
		if d.Code == "D110" {
			t.Fatal("D110 repetido tras reconstruir")
		}
	}
}

func TestCacheVacio(t *testing.T) {
	root := t.TempDir()
	r, err := Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r.CachePresent || r.CacheFresh {
		t.Fatalf("present=%v fresh=%v", r.CachePresent, r.CacheFresh)
	}
	if _, err := os.Stat(filepath.Join(root, cacheDir)); !os.IsNotExist(err) {
		t.Fatalf("se creó .dicc-cache en proyecto vacío: %v", err)
	}
}

func TestCacheNoCache(t *testing.T) {
	root := copiarProyectoCache(t)
	r, err := Load(root, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if r.CachePresent || r.CacheFresh {
		t.Fatalf("estados no-cache: %v/%v", r.CachePresent, r.CacheFresh)
	}
	if _, err := os.Stat(filepath.Join(root, cacheDir)); !os.IsNotExist(err) {
		t.Fatal("--no-cache creó cache")
	}
	r, err = Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r.CachePresent || r.CacheFresh {
		t.Fatal("primera con cache debería ser false/false")
	}
	r, err = Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if !r.CachePresent || !r.CacheFresh {
		t.Fatalf("segunda con cache: %v/%v", r.CachePresent, r.CacheFresh)
	}
}

func TestCacheSaveFallaSilenciosa(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("euid 0 ignora permisos")
	}
	root := copiarProyectoCache(t)
	if _, err := Load(root, Options{}); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, cacheDir)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(dir, 0o755)
	r, err := Load(root, Options{})
	if err != nil {
		t.Fatalf("Load falló por cache no escribible: %v", err)
	}
	if len(r.Project.Keys) != 1 {
		t.Fatalf("keys = %d", len(r.Project.Keys))
	}
}

func TestCacheInvisible(t *testing.T) {
	root1 := copiarProyectoCache(t)
	root2 := copiarProyectoCache(t)
	r1, err := Check(root1, Options{})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := Check(root2, Options{NoCache: true})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(r1.Diagnostics, r2.Diagnostics) {
		t.Fatalf("diagnósticos difieren")
	}
	if !reflect.DeepEqual(r1.Generated, r2.Generated) {
		t.Fatalf("generated difiere")
	}
}

func TestCacheSavedAtMinIntReparsea(t *testing.T) {
	root := copiarProyectoCache(t)
	if _, err := Load(root, Options{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(cachePath(root))
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(data, &raw); err != nil {
		t.Fatal(err)
	}
	raw["saved_at"] = float64(-1 << 63)
	files := raw["files"].(map[string]any)
	modelo := files["src/a.go"].(map[string]any)
	modelo["desc"] = "SENTINEL VIEJO"
	modelo["hash"] = "hash incorrecto"
	data, err = json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cachePath(root), data, 0o644); err != nil {
		t.Fatal(err)
	}

	r, err := Load(root, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if r.CacheFresh {
		t.Fatal("fresh con saved_at MinInt64")
	}
	if got := r.Project.Keys["DOM.SUB.CORE.X"].Desc; got != "Descripcion suficientemente larga" {
		t.Fatalf("desc = %q, se reutilizó el modelo viejo", got)
	}
}
