package index

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/BurntSushi/toml"
)

const taxonomyFile = "dicc.toml"

var reservedFieldNames = map[string]bool{
	"desc":       true,
	"archivo":    true,
	"max_fichas": true,
	"max_lineas": true,
}

// Taxonomy es la taxonomía declarada en dicc.toml.
type Taxonomy struct {
	Missing  bool
	Dominios map[string]Dominio
}

type Dominio struct {
	Desc        string
	Subdominios map[string]Subdominio
}

type Subdominio struct {
	Desc      string
	Conceptos map[string]Concepto
}

type Concepto struct {
	Desc                 string
	Archivo              string
	MaxFichas, MaxLineas int
}

// LoadTaxonomy lee y valida dicc.toml. El error devuelto es solo de I/O (salvo
// la ausencia del archivo, que se reporta con D011-A).
func LoadTaxonomy(root string) (*Taxonomy, []Diagnostic, error) {
	data, err := os.ReadFile(filepath.Join(root, taxonomyFile))
	if err != nil {
		if os.IsNotExist(err) {
			return &Taxonomy{Missing: true, Dominios: map[string]Dominio{}}, []Diagnostic{{
				Code:     "D011",
				Severity: Error,
				File:     taxonomyFile,
				Message:  "dicc.toml no encontrado",
			}}, nil
		}
		return nil, nil, err
	}

	t := &Taxonomy{Dominios: map[string]Dominio{}}
	var raw map[string]any
	if _, err := toml.Decode(string(data), &raw); err != nil {
		return t, []Diagnostic{diagD012(err.Error())}, nil
	}
	if len(raw) == 0 {
		return t, nil, nil
	}

	var diags []Diagnostic
	for _, name := range sortedMapKeys(raw) {
		v := raw[name]
		m, ok := v.(map[string]any)
		if !ok {
			diags = append(diags, diagD012(fmt.Sprintf("valor no tabla en la raíz: %q", name)))
			continue
		}
		if !validTableName(name) {
			diags = append(diags, diagD012(fmt.Sprintf("nombre de tabla inválido %q", name)))
			continue
		}
		d, ds := loadDominio(name, m)
		diags = append(diags, ds...)
		t.Dominios[name] = d
	}
	return t, diags, nil
}

func loadDominio(nombre string, m map[string]any) (Dominio, []Diagnostic) {
	d := Dominio{Desc: "", Subdominios: map[string]Subdominio{}}
	var diags []Diagnostic
	for _, k := range sortedMapKeys(m) {
		v := m[k]
		if k == "desc" {
			s, ok := v.(string)
			if !ok {
				diags = append(diags, diagD012(fmt.Sprintf("%q debe ser string en dominio %q", k, nombre)))
				continue
			}
			d.Desc = s
			continue
		}
		sub, ok := v.(map[string]any)
		if !ok {
			diags = append(diags, diagD012(fmt.Sprintf("campo desconocido %q en dominio %q", k, nombre)))
			continue
		}
		if !validTableName(k) {
			diags = append(diags, diagD012(fmt.Sprintf("nombre de tabla inválido %q en subdominio de %q", k, nombre)))
			continue
		}
		s, ds := loadSubdominio(nombre+"."+k, sub)
		diags = append(diags, ds...)
		d.Subdominios[k] = s
	}
	return d, diags
}

func loadSubdominio(id string, m map[string]any) (Subdominio, []Diagnostic) {
	s := Subdominio{Desc: "", Conceptos: map[string]Concepto{}}
	var diags []Diagnostic
	for _, k := range sortedMapKeys(m) {
		v := m[k]
		if k == "desc" {
			str, ok := v.(string)
			if !ok {
				diags = append(diags, diagD012(fmt.Sprintf("%q debe ser string en subdominio %q", k, id)))
				continue
			}
			s.Desc = str
			continue
		}
		con, ok := v.(map[string]any)
		if !ok {
			diags = append(diags, diagD012(fmt.Sprintf("campo desconocido %q en subdominio %q", k, id)))
			continue
		}
		if !validTableName(k) {
			diags = append(diags, diagD012(fmt.Sprintf("nombre de tabla inválido %q en concepto de %q", k, id)))
			continue
		}
		c, cs := loadConcepto(id+"."+k, k, con)
		diags = append(diags, cs...)
		s.Conceptos[k] = c
	}
	return s, diags
}

func loadConcepto(id, nombre string, m map[string]any) (Concepto, []Diagnostic) {
	c := Concepto{}
	var diags []Diagnostic
	descSeen := false
	descEmpty := false
	for _, k := range sortedMapKeys(m) {
		v := m[k]
		switch k {
		case "desc":
			descSeen = true
			s, ok := v.(string)
			if !ok {
				diags = append(diags, diagD012(fmt.Sprintf("%q debe ser string en concepto %q", k, id)))
				continue
			}
			c.Desc = s
			descEmpty = s == ""
		case "archivo":
			s, ok := v.(string)
			if !ok {
				diags = append(diags, diagD012(fmt.Sprintf("%q debe ser string en concepto %q", k, id)))
				continue
			}
			if !validTaxonomySegment(s) {
				diags = append(diags, diagD012(fmt.Sprintf("archivo inválido %q en concepto %q", s, id)))
				continue
			}
			c.Archivo = s
			if s == nombre {
				diags = append(diags, diagD109(s, id))
			}
		case "max_fichas", "max_lineas":
			n, ok := positiveInt(v)
			if !ok {
				diags = append(diags, diagD012(fmt.Sprintf("%q debe ser entero positivo en concepto %q", k, id)))
				continue
			}
			if k == "max_fichas" {
				c.MaxFichas = n
			} else {
				c.MaxLineas = n
			}
		default:
			if _, isMap := v.(map[string]any); isMap {
				diags = append(diags, diagD012(fmt.Sprintf("tabla de cuarto nivel %q en concepto %q", k, id)))
				continue
			}
			diags = append(diags, diagD012(fmt.Sprintf("campo desconocido %q en concepto %q", k, id)))
		}
	}
	if !descSeen || descEmpty {
		diags = append(diags, diagD108(id))
	}
	return c, diags
}

// Contains mira los tres primeros segmentos de keyID y describe el primero no declarado.
func (t *Taxonomy) Contains(keyID string) (bool, string) {
	segs := strings.Split(keyID, ".")
	if len(segs) < 1 {
		return false, fmt.Sprintf("dominio %q", "")
	}
	d, ok := t.Dominios[segs[0]]
	if !ok {
		return false, fmt.Sprintf("dominio %q", segs[0])
	}
	if len(segs) < 2 {
		return false, fmt.Sprintf("subdominio %q", "")
	}
	s, ok := d.Subdominios[segs[1]]
	if !ok {
		return false, fmt.Sprintf("subdominio %q", segs[1])
	}
	if len(segs) < 3 {
		return false, fmt.Sprintf("concepto %q", "")
	}
	if _, ok := s.Conceptos[segs[2]]; !ok {
		return false, fmt.Sprintf("concepto %q", segs[2])
	}
	return true, ""
}

// Empty es true si no hay ningún concepto declarado.
func (t *Taxonomy) Empty() bool {
	for _, d := range t.Dominios {
		for _, s := range d.Subdominios {
			if len(s.Conceptos) > 0 {
				return false
			}
		}
	}
	return true
}

func validTableName(name string) bool {
	if reservedFieldNames[name] {
		return false
	}
	return validTaxonomySegment(name)
}

func validTaxonomySegment(s string) bool {
	return validSegment(s) && utf8.RuneCountInString(s) <= maxSegmento
}

func positiveInt(v any) (int, bool) {
	maxInt := int64(^uint(0) >> 1)
	switch n := v.(type) {
	case int64:
		if n <= 0 || n > maxInt {
			return 0, false
		}
		return int(n), true
	case int:
		if n <= 0 {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

func sortedMapKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func diagD012(detalle string) Diagnostic {
	return Diagnostic{
		Code:     "D012",
		Severity: Error,
		File:     taxonomyFile,
		Message:  "dicc.toml inválido: " + detalle,
	}
}

func diagD108(id string) Diagnostic {
	return Diagnostic{
		Code:     "D108",
		Severity: Warning,
		File:     taxonomyFile,
		Message:  fmt.Sprintf("concepto %q sin desc en dicc.toml", id),
	}
}

func diagD109(nombre, id string) Diagnostic {
	return Diagnostic{
		Code:     "D109",
		Severity: Warning,
		File:     taxonomyFile,
		Message:  fmt.Sprintf("archivo %q redundante en concepto %q", nombre, id),
	}
}
