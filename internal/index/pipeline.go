package index

import (
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
)

// Options controla el comportamiento del pipeline.
type Options struct {
	NoCache bool
}

// minParallelFiles evita goroutines en proyectos chicos, donde el overhead
// supera la ganancia.
const minParallelFiles = 256

// LoadResult es el resultado de Load (etapas 1–4).
type LoadResult struct {
	Project      *ProjectModel
	Diagnostics  []Diagnostic
	CachePresent bool
	CacheFresh   bool
}

// CheckResult es el resultado de Check (etapas 1–8).
type CheckResult struct {
	Project      *ProjectModel
	Taxonomy     *Taxonomy
	Generated    map[string]string
	Diagnostics  []Diagnostic
	CachePresent bool
	CacheFresh   bool
}

// Load ejecuta las etapas 1–4: escaneo, parseo y agregado. No usa taxonomía
// ni escribe en disco. El error es solo de I/O o de root inválido.
func Load(root string, opts Options) (*LoadResult, error) {
	paths, err := ScanFiles(root)
	if err != nil {
		return nil, err
	}

	var cache *Cache
	var cacheDiags []Diagnostic
	cachePresent, cacheFresh := false, false
	if !opts.NoCache {
		cache, cacheDiags = LoadCache(root)
		cachePresent = cache.present
		cacheFresh = cache.present && cache.versionOK
	}

	type parseWork struct {
		idx int
		rel string
		abs string
		fi  os.FileInfo
		src []byte
	}

	results := make([]*FileModel, len(paths))
	errs := make([]error, len(paths))
	var pendientes []parseWork

	// Fase serial: stat y cache. Los archivos frescos quedan resueltos acá.
	for i, rel := range paths {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		fi, err := os.Stat(abs)
		if err != nil {
			return nil, err
		}

		var fm *FileModel
		fresh := false
		var src []byte
		if cache != nil {
			fm, fresh = cache.Lookup(rel, fi, func() ([]byte, error) {
				b, readErr := os.ReadFile(abs)
				if readErr == nil {
					src = b
				}
				return b, readErr
			})
		}
		if fresh {
			results[i] = fm
			continue
		}
		pendientes = append(pendientes, parseWork{idx: i, rel: rel, abs: abs, fi: fi, src: src})
	}

	// Fase de parseo: serial para proyectos chicos, worker pool para grandes.
	if len(pendientes) > 0 {
		if len(pendientes) < minParallelFiles {
			for i := range pendientes {
				p := &pendientes[i]
				results[p.idx], errs[p.idx] = parseFile(p.abs, p.rel, p.fi, p.src)
				p.src = nil
			}
		} else {
			workers := runtime.GOMAXPROCS(0)
			if workers > 8 {
				workers = 8
			}
			if workers > len(pendientes) {
				workers = len(pendientes)
			}
			var next atomic.Int64
			var wg sync.WaitGroup
			wg.Add(workers)
			for w := 0; w < workers; w++ {
				go func() {
					defer wg.Done()
					for {
						i := int(next.Add(1)) - 1
						if i >= len(pendientes) {
							return
						}
						p := &pendientes[i]
						fm, err := parseFile(p.abs, p.rel, p.fi, p.src)
						p.src = nil
						results[p.idx] = fm
						errs[p.idx] = err
					}
				}()
			}
			wg.Wait()
		}
		cacheFresh = false
	}

	models := map[string]*FileModel{}
	diags := append([]Diagnostic{}, cacheDiags...)
	for i, rel := range paths {
		if errs[i] != nil {
			return nil, errs[i]
		}
		fm := results[i]
		models[rel] = fm
		diags = append(diags, fm.Diagnostics...)
	}
	if cache != nil {
		for _, p := range pendientes {
			cache.Put(p.rel, results[p.idx])
		}
	}

	if cache != nil {
		cache.Prune(paths)
		if cache.pruned {
			cacheFresh = false
		}
		if cache.dirty || len(cacheDiags) > 0 {
			_ = cache.Save(root)
		}
	}

	project, aggDiags := Aggregate(models)
	diags = append(diags, aggDiags...)
	SortDiagnostics(diags)

	return &LoadResult{
		Project:      project,
		Diagnostics:  diags,
		CachePresent: cachePresent,
		CacheFresh:   cacheFresh,
	}, nil
}

// Check ejecuta las etapas 1–8 y ordena los diagnósticos. No escribe nada.
func Check(root string, opts Options) (*CheckResult, error) {
	load, err := Load(root, opts)
	if err != nil {
		return nil, err
	}

	tax, taxDiags, err := LoadTaxonomy(root)
	if err != nil {
		return nil, err
	}

	valDiags := Validate(load.Project, tax, root)
	generated, projDiags := Project(load.Project, tax)
	orphanDiags := FindOrphans(root, generated)

	all := make([]Diagnostic, 0, len(load.Diagnostics)+len(taxDiags)+len(valDiags)+len(projDiags)+len(orphanDiags))
	all = append(all, load.Diagnostics...)
	all = append(all, taxDiags...)
	all = append(all, valDiags...)
	all = append(all, projDiags...)
	all = append(all, orphanDiags...)
	SortDiagnostics(all)

	return &CheckResult{
		Project:      load.Project,
		Taxonomy:     tax,
		Generated:    generated,
		Diagnostics:  all,
		CachePresent: load.CachePresent,
		CacheFresh:   load.CacheFresh,
	}, nil
}
