package index

import (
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

	models := map[string]*FileModel{}
	var diags []Diagnostic
	for _, rel := range paths {
		fm, err := ParseFile(filepath.Join(root, filepath.FromSlash(rel)), rel)
		if err != nil {
			return nil, err
		}
		models[rel] = fm
		diags = append(diags, fm.Diagnostics...)
	}

	project, aggDiags := Aggregate(models)
	diags = append(diags, aggDiags...)
	SortDiagnostics(diags)

	return &LoadResult{Project: project, Diagnostics: diags}, nil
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
