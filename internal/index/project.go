package index

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	maxFichasPorDefecto = 50
	maxLineasPorDefecto = 800
	maxRuta             = 200

	generatedMarker = "<!-- autogenerado por dicc; no editar a mano -->"
	// shortcut: el marcador está en la línea 3; 64 KiB cubre cualquier desc realista.
	// Si se admiten títulos mayores, leer las primeras líneas en vez de un límite fijo.
	maxOrphanHead = 64 << 10
)

// Project devuelve las rutas de dicc/ y su contenido. No escribe nada.
// Omite en silencio las keys fuera de taxonomía (D013 lo emite Validate).
func Project(p *ProjectModel, t *Taxonomy) (map[string]string, []Diagnostic) {
	generated := map[string]string{}
	if p == nil || t == nil || t.Missing || t.Empty() {
		return generated, nil
	}

	varsPorKey := map[string][]Var{}
	for _, v := range p.Vars {
		varsPorKey[v.KeyID] = append(varsPorKey[v.KeyID], v)
	}

	grupos := map[string][]*Key{}
	for id, k := range p.Keys {
		if k == nil {
			continue
		}
		ok, _ := t.Contains(id)
		if !ok {
			continue
		}
		segs := strings.Split(id, ".")
		if len(segs) < 3 {
			continue
		}
		cid := strings.Join(segs[:3], ".")
		grupos[cid] = append(grupos[cid], k)
	}

	conceptos := make([]string, 0, len(grupos))
	for cid := range grupos {
		conceptos = append(conceptos, cid)
	}
	sort.Strings(conceptos)

	var diags []Diagnostic
	var intentos []string
	add := func(ruta, contenido string) {
		intentos = append(intentos, ruta)
		if _, ok := generated[ruta]; !ok {
			generated[ruta] = contenido
		}
	}

	for _, cid := range conceptos {
		segs := strings.Split(cid, ".")
		dom, sub, con := segs[0], segs[1], segs[2]
		c := t.Dominios[dom].Subdominios[sub].Conceptos[con]

		keys := grupos[cid]
		sort.SliceStable(keys, func(i, j int) bool { return keys[i].ID < keys[j].ID })

		titulo := c.Desc
		if titulo == "" {
			titulo = cid
		}
		base := c.Archivo
		if base == "" {
			base = con
		}
		maxFichas, maxLineas := c.MaxFichas, c.MaxLineas
		if maxFichas <= 0 {
			maxFichas = maxFichasPorDefecto
		}
		if maxLineas <= 0 {
			maxLineas = maxLineasPorDefecto
		}

		partir := func() {
			partes := map[string][]*Key{}
			for _, k := range keys {
				seg4 := strings.Split(k.ID, ".")[3]
				partes[seg4] = append(partes[seg4], k)
			}
			seg4s := make([]string, 0, len(partes))
			for s := range partes {
				seg4s = append(seg4s, s)
			}
			sort.Strings(seg4s)
			for _, s := range seg4s {
				ruta := "dicc/" + dom + "/" + sub + "/" + base + "/" + s + ".md"
				contenido := renderKeys(titulo+"  — "+s, partes[s], varsPorKey)
				add(ruta, contenido)
			}
		}

		// Si max_fichas ya obliga a partir, evitar renderizar el archivo único.
		if len(keys) > maxFichas && todasCincoOMas(keys) {
			partir()
			continue
		}

		unico := renderKeys(titulo, keys, varsPorKey)
		excede := len(keys) > maxFichas || strings.Count(unico, "\n") > maxLineas
		if excede && todasCincoOMas(keys) {
			partir()
			continue
		}
		if excede {
			diags = append(diags, Diagnostic{
				Code:     "D111",
				Severity: Warning,
				File:     taxonomyFile,
				Message:  fmt.Sprintf("concepto %q supera umbral y no tiene segmento para partir", cid),
			})
		}
		ruta := "dicc/" + dom + "/" + sub + "/" + base + ".md"
		add(ruta, unico)
	}

	diags = append(diags, colisiones(intentos)...)
	diags = append(diags, rutasLargas(generated)...)
	return generated, diags
}

// IsGeneratedDoc informa si el contenido tiene el marcador de archivo generado por dicc.
func IsGeneratedDoc(data []byte) bool {
	return bytes.Contains(data, []byte(generatedMarker))
}

// FindOrphans recorre dicc/ y reporta los .md autogenerados por dicc que no están en
// generated. Los .md manuales (sin el marcador) se ignoran. Solo lectura.
func FindOrphans(root string, generated map[string]string) []Diagnostic {
	dir := filepath.Join(root, "dicc")
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return nil
	}

	var huerfanos []string
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return nil
		}
		rel = filepath.ToSlash(rel)
		if _, ok := generated[rel]; ok {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		data, err := io.ReadAll(io.LimitReader(f, maxOrphanHead))
		f.Close()
		if err != nil || !IsGeneratedDoc(data) {
			return nil
		}
		huerfanos = append(huerfanos, rel)
		return nil
	})
	sort.Strings(huerfanos)

	diags := make([]Diagnostic, 0, len(huerfanos))
	for _, r := range huerfanos {
		diags = append(diags, Diagnostic{
			Code:     "D103",
			Severity: Warning,
			File:     r,
			Message:  fmt.Sprintf("archivo huérfano %q en dicc/", r),
		})
	}
	return diags
}

func renderKeys(titulo string, keys []*Key, varsPorKey map[string][]Var) string {
	var b strings.Builder
	tam := len(titulo) + 64
	for _, k := range keys {
		tam += len(k.ID) + len(k.Desc) + 48
	}
	b.Grow(tam)
	fmt.Fprintf(&b, "# %s\n\n", titulo)
	b.WriteString(generatedMarker + "\n\n")
	for _, k := range keys {
		fmt.Fprintf(&b, "## %s\n\n", k.ID)
		if k.Desc != "" {
			fmt.Fprintf(&b, "%s\n\n", k.Desc)
		}
		if k.Estado != "" {
			fmt.Fprintf(&b, "- **Estado:** %s\n", k.Estado)
		}
		if k.Fase != "" {
			fmt.Fprintf(&b, "- **Fase:** %s\n", k.Fase)
		}
		if len(k.Notas) > 0 {
			b.WriteString("- **Notas:**\n")
			for _, n := range k.Notas {
				fmt.Fprintf(&b, "  - %s\n", n)
			}
		}
		if len(k.Deps) > 0 {
			fmt.Fprintf(&b, "- **Dependencias:** %s\n", strings.Join(k.Deps, ", "))
		}
		if len(k.Assets) > 0 {
			fmt.Fprintf(&b, "- **Assets:** %s\n", strings.Join(k.Assets, ", "))
		}
		if k.Origin.Symbol != "" {
			fmt.Fprintf(&b, "- **Origen:** %s → %s\n", k.Origin.File, k.Origin.Symbol)
		} else {
			fmt.Fprintf(&b, "- **Origen:** %s\n", k.Origin.File)
		}
		if vs := varsPorKey[k.ID]; len(vs) > 0 {
			b.WriteString("\n### Variables\n\n| Nombre | Descripción |\n|---|---|\n")
			for _, v := range vs {
				fmt.Fprintf(&b, "| %s | %s |\n", escaparCelda(v.Name), escaparCelda(v.Desc))
			}
		}
		b.WriteString("\n---\n\n")
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func escaparCelda(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, "|", `\|`)
}

func todasCincoOMas(keys []*Key) bool {
	for _, k := range keys {
		if len(strings.Split(k.ID, ".")) < 5 {
			return false
		}
	}
	return true
}

func colisiones(intentos []string) []Diagnostic {
	primera := map[string]string{}

	var diags []Diagnostic
	for _, r := range intentos {
		fold := strings.ToLower(r)
		if otra, ok := primera[fold]; ok {
			diags = append(diags, Diagnostic{
				Code:     "D016",
				Severity: Error,
				File:     r,
				Message:  fmt.Sprintf("ruta %q colisiona con %q", r, otra),
			})
			continue
		}
		primera[fold] = r
	}
	return diags
}

func rutasLargas(generated map[string]string) []Diagnostic {
	rutas := make([]string, 0, len(generated))
	for r := range generated {
		rutas = append(rutas, r)
	}
	sort.Strings(rutas)

	var diags []Diagnostic
	for _, r := range rutas {
		if utf8.RuneCountInString(r) > maxRuta {
			diags = append(diags, Diagnostic{
				Code:     "D112",
				Severity: Warning,
				File:     r,
				Message:  fmt.Sprintf("ruta %q excede 200 caracteres", r),
			})
		}
	}
	return diags
}
