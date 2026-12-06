package explore

import (
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

const maxDocBytes = 256 << 10

// Snapshot es la vista de solo lectura que consume la interfaz.
type Snapshot struct {
	Root        string       `json:"root"`
	Estados     []string     `json:"estados"`
	Taxonomy    TaxonomyView `json:"taxonomy"`
	Keys        []KeyView    `json:"keys"`
	Docs        []DocView    `json:"docs"`
	Diagnostics []DiagView   `json:"diagnostics"`
	Counts      Counts       `json:"counts"`
}

type TaxonomyView struct {
	Present bool         `json:"present"`
	Empty   bool         `json:"empty"`
	Domains []DomainView `json:"domains"`
}

type DomainView struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Desc       string          `json:"desc,omitempty"`
	Subdomains []SubdomainView `json:"subdomains"`
}

type SubdomainView struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Desc     string        `json:"desc,omitempty"`
	Concepts []ConceptView `json:"concepts"`
}

type ConceptView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Desc     string `json:"desc,omitempty"`
	KeyCount int    `json:"key_count"`
}

type KeyView struct {
	ID         string       `json:"id"`
	Desc       string       `json:"desc,omitempty"`
	Estado     string       `json:"estado,omitempty"`
	Fase       string       `json:"fase,omitempty"`
	Notas      []string     `json:"notas,omitempty"`
	Deps       []string     `json:"deps,omitempty"`
	Assets     []string     `json:"assets,omitempty"`
	Vars       []VarView    `json:"vars,omitempty"`
	Origin     index.Origin `json:"origin"`
	Category   string       `json:"category,omitempty"`
	Classified bool         `json:"classified"`
}

type VarView struct {
	Name string `json:"name"`
	Desc string `json:"desc,omitempty"`
}

// DocView es un .md de dicc/. Kind es generated, orphan o manual.
type DocView struct {
	Path      string `json:"path"`
	Kind      string `json:"kind"`
	Content   string `json:"content,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

type DiagView struct {
	Code     string   `json:"code"`
	Severity string   `json:"severity"`
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	Message  string   `json:"message"`
	Hints    []string `json:"hints,omitempty"`
}

type Counts struct {
	Keys         int `json:"keys"`
	Classified   int `json:"classified"`
	Unclassified int `json:"unclassified"`
	Docs         int `json:"docs"`
	Generated    int `json:"generated"`
	Orphans      int `json:"orphans"`
	Manual       int `json:"manual"`
	Errors       int `json:"errors"`
	Warnings     int `json:"warnings"`
}

// Build arma el snapshot sin escribir nada: ni cache, ni dicc/, ni dicc.toml.
func Build(root string) (*Snapshot, error) {
	res, err := index.Check(root, index.Options{NoCache: true})
	if err != nil {
		return nil, err
	}

	s := &Snapshot{
		Root:        root,
		Estados:     append([]string(nil), index.EstadosValidos...),
		Taxonomy:    buildTaxonomy(res),
		Keys:        buildKeys(res),
		Docs:        scanDocs(root, res.Generated),
		Diagnostics: buildDiagnostics(res.Diagnostics),
	}
	s.Counts = countSnapshot(s)
	return s, nil
}

func buildTaxonomy(res *index.CheckResult) TaxonomyView {
	v := TaxonomyView{}
	if res.Taxonomy == nil {
		return v
	}
	v.Present = !res.Taxonomy.Missing
	v.Empty = res.Taxonomy.Empty()

	conteo := map[string]int{}
	for _, k := range res.Project.Keys {
		if k == nil {
			continue
		}
		if ok, _ := res.Taxonomy.Contains(k.ID); ok {
			conteo[conceptID(k.ID)]++
		}
	}

	for _, dn := range sortedNames(res.Taxonomy.Dominios) {
		d := res.Taxonomy.Dominios[dn]
		dv := DomainView{ID: dn, Name: dn, Desc: d.Desc}
		for _, sn := range sortedNames(d.Subdominios) {
			s := d.Subdominios[sn]
			sv := SubdomainView{ID: dn + "." + sn, Name: sn, Desc: s.Desc}
			for _, cn := range sortedNames(s.Conceptos) {
				c := s.Conceptos[cn]
				id := dn + "." + sn + "." + cn
				sv.Concepts = append(sv.Concepts, ConceptView{
					ID:       id,
					Name:     cn,
					Desc:     c.Desc,
					KeyCount: conteo[id],
				})
			}
			dv.Subdomains = append(dv.Subdomains, sv)
		}
		v.Domains = append(v.Domains, dv)
	}
	return v
}

func buildKeys(res *index.CheckResult) []KeyView {
	vars := map[string][]VarView{}
	for _, v := range res.Project.Vars {
		vars[v.KeyID] = append(vars[v.KeyID], VarView{Name: v.Name, Desc: v.Desc})
	}

	out := make([]KeyView, 0, len(res.Project.Keys))
	for _, k := range index.SortedKeys(res.Project) {
		kv := KeyView{
			ID:       k.ID,
			Desc:     k.Desc,
			Estado:   k.Estado,
			Fase:     k.Fase,
			Notas:    k.Notas,
			Deps:     k.Deps,
			Assets:   k.Assets,
			Vars:     vars[k.ID],
			Origin:   k.Origin,
			Category: conceptID(k.ID),
		}
		if kv.Category != "" && res.Taxonomy != nil && !res.Taxonomy.Missing {
			kv.Classified, _ = res.Taxonomy.Contains(k.ID)
		}
		out = append(out, kv)
	}
	return out
}

// scanDocs clasifica los .md de dicc/ comparando el marcador con las rutas esperadas.
// Es tolerante: los archivos ilegibles se omiten en vez de romper el explorador.
func scanDocs(root string, generated map[string]string) []DocView {
	dir := filepath.Join(root, "dicc")
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return nil
	}

	var docs []DocView
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || d.Type()&fs.ModeSymlink != 0 || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)

		data, truncated, err := readDoc(p)
		if err != nil {
			return nil
		}
		doc := DocView{Path: rel}
		if index.IsGeneratedDoc(data) {
			if _, ok := generated[rel]; ok {
				doc.Kind = "generated"
			} else {
				doc.Kind = "orphan"
			}
		} else {
			doc.Kind = "manual"
		}
		if doc.Kind != "generated" {
			doc.Content = string(data)
			doc.Truncated = truncated
		}
		docs = append(docs, doc)
		return nil
	})
	sort.Slice(docs, func(i, j int) bool { return docs[i].Path < docs[j].Path })
	return docs
}

func readDoc(path string) ([]byte, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxDocBytes+1))
	if err != nil {
		return nil, false, err
	}
	if len(data) > maxDocBytes {
		return data[:maxDocBytes], true, nil
	}
	return data, false, nil
}

func buildDiagnostics(ds []index.Diagnostic) []DiagView {
	out := make([]DiagView, 0, len(ds))
	for _, d := range ds {
		out = append(out, DiagView{
			Code:     d.Code,
			Severity: d.Severity.String(),
			File:     d.File,
			Line:     d.Line,
			Message:  d.Message,
			Hints:    index.Hint(d),
		})
	}
	return out
}

func countSnapshot(s *Snapshot) Counts {
	c := Counts{
		Keys: len(s.Keys),
		Docs: len(s.Docs),
	}
	for _, k := range s.Keys {
		if k.Classified {
			c.Classified++
		} else {
			c.Unclassified++
		}
	}
	for _, d := range s.Docs {
		switch d.Kind {
		case "generated":
			c.Generated++
		case "orphan":
			c.Orphans++
		case "manual":
			c.Manual++
		}
	}
	for _, d := range s.Diagnostics {
		if d.Severity == "error" {
			c.Errors++
		} else {
			c.Warnings++
		}
	}
	return c
}

// conceptID devuelve los tres primeros segmentos de una key, o "" si no los tiene.
func conceptID(id string) string {
	segs := strings.Split(id, ".")
	if len(segs) < 3 {
		return ""
	}
	return strings.Join(segs[:3], ".")
}

func sortedNames[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
