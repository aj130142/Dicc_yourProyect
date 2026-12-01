package index

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
)

// Validate ejecuta la etapa 6 (§6.2): D010, D011-B, D013 y D104.
// Recibe la taxonomía ya cargada; no la vuelve a leer.
func Validate(p *ProjectModel, t *Taxonomy, root string) []Diagnostic {
	if p == nil {
		return nil
	}

	var diags []Diagnostic

	// D010: existencia de cada asset.
	for _, a := range p.Assets {
		if !assetExists(root, a.Path) {
			diags = append(diags, Diagnostic{
				Code:     "D010",
				Severity: Error,
				File:     a.Origin.File,
				Line:     a.Origin.Line,
				Message:  fmt.Sprintf("asset %q no existe en disco", a.Path),
			})
		}
	}

	// Sin taxonomía o con dicc.toml ausente: termina.
	if t == nil || t.Missing {
		return diags
	}

	// D011-B: taxonomía vacía con claves.
	if t.Empty() {
		claves := 0
		for _, k := range p.Keys {
			if k != nil {
				claves++
			}
		}
		if claves > 0 {
			diags = append(diags, Diagnostic{
				Code:     "D011",
				Severity: Error,
				File:     taxonomyFile,
				Message:  fmt.Sprintf("dicc.toml está vacío y el código tiene %d claves", claves),
			})
		}
		return diags
	}

	// D013: keys fuera de taxonomía.
	ids := make([]string, 0, len(p.Keys))
	for id := range p.Keys {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		k := p.Keys[id]
		if k == nil {
			continue
		}
		if ok, detalle := t.Contains(id); !ok {
			diags = append(diags, Diagnostic{
				Code:     "D013",
				Severity: Error,
				File:     k.Origin.File,
				Line:     k.Origin.Line,
				Message:  fmt.Sprintf("key %q fuera de taxonomía: %s no declarado", id, detalle),
			})
		}
	}

	// D104: conceptos declarados sin keys.
	usados := map[string]bool{}
	for id, k := range p.Keys {
		if k == nil {
			continue
		}
		segs := strings.Split(id, ".")
		if len(segs) >= 3 {
			usados[strings.Join(segs[:3], ".")] = true
		}
	}
	for _, dom := range sortedMapKeys(t.Dominios) {
		d := t.Dominios[dom]
		for _, sub := range sortedMapKeys(d.Subdominios) {
			s := d.Subdominios[sub]
			for _, con := range sortedMapKeys(s.Conceptos) {
				id := dom + "." + sub + "." + con
				if !usados[id] {
					diags = append(diags, Diagnostic{
						Code:     "D104",
						Severity: Warning,
						File:     taxonomyFile,
						Message:  fmt.Sprintf("concepto %q declarado sin claves", id),
					})
				}
			}
		}
	}

	return diags
}

func assetExists(root, rel string) bool {
	if path.IsAbs(rel) {
		return false
	}
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return false
	}
	_, err := os.Stat(filepath.Join(root, rel))
	return err == nil
}
