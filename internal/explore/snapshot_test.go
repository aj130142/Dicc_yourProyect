package explore

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

func TestBuildTestdataOK(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "testdata", "ok"))
	if err != nil {
		t.Fatal(err)
	}
	s, err := Build(root)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if !s.Taxonomy.Present || s.Taxonomy.Empty {
		t.Fatalf("taxonomía: present=%v empty=%v", s.Taxonomy.Present, s.Taxonomy.Empty)
	}
	if len(s.Keys) == 0 || s.Counts.Keys != len(s.Keys) {
		t.Fatalf("keys: %d, counts %d", len(s.Keys), s.Counts.Keys)
	}
	if s.Counts.Errors != 0 {
		t.Fatalf("errores inesperados: %+v", s.Diagnostics)
	}
	if s.Counts.Unclassified != 0 {
		t.Fatalf("keys sin clasificar: %d", s.Counts.Unclassified)
	}

	alfa := findKey(s.Keys, "DOM.SUB.CORE.ALFA")
	if alfa == nil {
		t.Fatal("falta DOM.SUB.CORE.ALFA")
	}
	if alfa.Estado != "hecho" || alfa.Fase != "beta" {
		t.Fatalf("estado/fase de ALFA: %q/%q", alfa.Estado, alfa.Fase)
	}
	if len(alfa.Notas) != 2 || len(alfa.Deps) != 1 || len(alfa.Assets) != 1 {
		t.Fatalf("ALFA notas/deps/assets: %+v", alfa)
	}
	if alfa.Category != "DOM.SUB.CORE" || !alfa.Classified {
		t.Fatalf("categoría de ALFA: %+v", alfa)
	}
	if alfa.Origin.File == "" || alfa.Origin.Line == 0 {
		t.Fatalf("origen de ALFA vacío: %+v", alfa.Origin)
	}

	aux := findKey(s.Keys, "DOM.SUB.EXTRA.AUX1")
	if aux == nil || len(aux.Vars) != 1 || aux.Vars[0].Name != "v" {
		t.Fatalf("vars de AUX1: %+v", aux)
	}
}

func TestBuildMissingTaxonomy(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "main.go", `package main

//dicc:key DOM.SUB.CORE.K1
//dicc:desc Descripción de K1
func K1() {}
`)
	s, err := Build(root)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if s.Taxonomy.Present {
		t.Fatal("taxonomía presente sin dicc.toml")
	}
	if len(s.Keys) != 1 || s.Keys[0].Classified {
		t.Fatalf("keys: %+v", s.Keys)
	}
	if !hasDiag(s.Diagnostics, "D011") {
		t.Fatalf("falta D011: %+v", s.Diagnostics)
	}
}

func TestEmptyConceptAppearsInTree(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "dicc.toml", `[DOM]
desc = "Dominio"

[DOM.SUB.VACIO]
desc = "Concepto sin keys"
`)
	writeFile(t, root, "main.go", `package main

//dicc:key DOM.SUB.OTRO.K1
//dicc:desc Descripción de K1
func K1() {}
`)
	s, err := Build(root)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	var vacio *ConceptView
	for _, d := range s.Taxonomy.Domains {
		for _, sub := range d.Subdomains {
			for i := range sub.Concepts {
				if sub.Concepts[i].ID == "DOM.SUB.VACIO" {
					vacio = &sub.Concepts[i]
				}
			}
		}
	}
	if vacio == nil {
		t.Fatal("no aparece DOM.SUB.VACIO")
	}
	if vacio.KeyCount != 0 {
		t.Fatalf("KeyCount = %d", vacio.KeyCount)
	}
	if s.Counts.Unclassified != 1 {
		t.Fatalf("unclassified = %d", s.Counts.Unclassified)
	}
}

func TestScanDocsClassification(t *testing.T) {
	root := tempProject(t)
	res, err := index.Check(root, index.Options{NoCache: true})
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if len(res.Generated) == 0 {
		t.Fatal("el proyecto de prueba no generó documentos")
	}
	for path, content := range res.Generated {
		writeFile(t, root, path, content)
	}
	writeFile(t, root, "dicc/DOM/SUB/VIEJO.md", "<!-- autogenerado por dicc; no editar a mano -->\n# viejo\n")
	writeFile(t, root, "dicc/manual/nota.md", "# Nota manual\n")

	s, err := Build(root)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if s.Counts.Docs != 3 || s.Counts.Generated != 1 || s.Counts.Orphans != 1 || s.Counts.Manual != 1 {
		t.Fatalf("counts de docs: %+v", s.Counts)
	}
	if doc := findDoc(s.Docs, "dicc/DOM/SUB/CORE.md"); doc == nil || doc.Kind != "generated" || doc.Content != "" {
		t.Fatalf("doc generado: %+v", doc)
	}
	if doc := findDoc(s.Docs, "dicc/DOM/SUB/VIEJO.md"); doc == nil || doc.Kind != "orphan" || !strings.Contains(doc.Content, "# viejo") {
		t.Fatalf("doc huérfano: %+v", doc)
	}
	if doc := findDoc(s.Docs, "dicc/manual/nota.md"); doc == nil || doc.Kind != "manual" || !strings.Contains(doc.Content, "Nota manual") {
		t.Fatalf("doc manual: %+v", doc)
	}
}

func TestBuildDoesNotWrite(t *testing.T) {
	root := tempProject(t)
	if _, err := Build(root); err != nil {
		t.Fatalf("Build: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".dicc-cache")); !os.IsNotExist(err) {
		t.Fatalf(".dicc-cache existe o falló el stat: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "dicc")); !os.IsNotExist(err) {
		t.Fatalf("dicc/ existe o falló el stat: %v", err)
	}
}

func TestReadDocTruncates(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "grande.md")
	content := strings.Repeat("a", maxDocBytes+10)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	data, truncated, err := readDoc(path)
	if err != nil {
		t.Fatalf("readDoc: %v", err)
	}
	if !truncated || len(data) != maxDocBytes {
		t.Fatalf("truncated=%v len=%d", truncated, len(data))
	}
}

func tempProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeFile(t, root, "dicc.toml", `[DOM]
desc = "Dominio"

[DOM.SUB]
desc = "Subdominio"

[DOM.SUB.CORE]
desc = "Concepto"
`)
	writeFile(t, root, "main.go", `package main

//dicc:key DOM.SUB.CORE.K1
//dicc:desc Descripción de K1
//dicc:estado hecho
//dicc:deps DOM.SUB.CORE.K2
func K1() {}

//dicc:key DOM.SUB.CORE.K2
//dicc:desc Descripción de K2
func K2() {}
`)
	return root
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func findKey(keys []KeyView, id string) *KeyView {
	for i := range keys {
		if keys[i].ID == id {
			return &keys[i]
		}
	}
	return nil
}

func findDoc(docs []DocView, path string) *DocView {
	for i := range docs {
		if docs[i].Path == path {
			return &docs[i]
		}
	}
	return nil
}

func hasDiag(ds []DiagView, code string) bool {
	for _, d := range ds {
		if d.Code == code {
			return true
		}
	}
	return false
}
