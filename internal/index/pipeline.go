package index

import (
	"os"
	"path/filepath"
)

// Options controla el comportamiento del pipeline.
type Options struct {
	NoCache bool
}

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

	models := map[string]*FileModel{}
	diags := append([]Diagnostic{}, cacheDiags...)
	for _, rel := range paths {
		abs := filepath.Join(root, filepath.FromSlash(rel))
		fi, err := os.Stat(abs)
		if err != nil {
			return nil, err
		}

		var fm *FileModel
		fresh := false
		if cache != nil {
			fm, fresh = cache.Lookup(rel, fi, func() ([]byte, error) {
				return os.ReadFile(abs)
			})
		}
		if !fresh {
			fm, err = ParseFile(abs, rel)
			if err != nil {
				return nil, err
			}
			if cache != nil {
				cache.Put(rel, fm)
			}
			cacheFresh = false
		}
		models[rel] = fm
		diags = append(diags, fm.Diagnostics...)
	}

	if cache != nil {
		cache.Prune(paths)
		if cache.pruned {
			cacheFresh = false
		}
		if len(paths) > 0 || cache.present || len(cacheDiags) > 0 {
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
