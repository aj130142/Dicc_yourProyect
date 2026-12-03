package index

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

type keyJSON struct {
	ID     string `json:"id"`
	File   string `json:"file"`
	Line   int    `json:"line"`
	Desc   string `json:"desc"`
	Estado string `json:"estado,omitempty"`
}

type varJSON struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
}

type getJSON struct {
	ID      string    `json:"id"`
	Desc    string    `json:"desc"`
	File    string    `json:"file"`
	Line    int       `json:"line"`
	Estado  string    `json:"estado,omitempty"`
	Fase    string    `json:"fase,omitempty"`
	Simbolo string    `json:"simbolo,omitempty"`
	Notas   []string  `json:"notas,omitempty"`
	Deps    []string  `json:"deps,omitempty"`
	Assets  []string  `json:"assets,omitempty"`
	Vars    []varJSON `json:"vars,omitempty"`
}

// SortedKeys devuelve las keys del modelo ordenadas por ID.
func SortedKeys(p *ProjectModel) []*Key {
	if p == nil {
		return nil
	}
	keys := make([]*Key, 0, len(p.Keys))
	for _, k := range p.Keys {
		if k != nil {
			keys = append(keys, k)
		}
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].ID < keys[j].ID })
	return keys
}

// FindKeys filtra por substring case-insensitive en ID o Desc.
func FindKeys(p *ProjectModel, texto string) []*Key {
	texto = strings.ToLower(texto)
	keys := make([]*Key, 0)
	for _, k := range SortedKeys(p) {
		if strings.Contains(strings.ToLower(k.ID), texto) || strings.Contains(strings.ToLower(k.Desc), texto) {
			keys = append(keys, k)
		}
	}
	return keys
}

// VarsForKey devuelve las vars de una key en el orden de ProjectModel.Vars.
func VarsForKey(p *ProjectModel, keyID string) []Var {
	if p == nil {
		return nil
	}
	var vars []Var
	for _, v := range p.Vars {
		if v.KeyID == keyID {
			vars = append(vars, v)
		}
	}
	return vars
}

// FormatLS formatea una lista compacta en plain, json o toon.
func FormatLS(keys []*Key, format string) (string, error) {
	switch format {
	case "", "plain":
		var b strings.Builder
		for _, k := range keys {
			fmt.Fprintf(&b, "%s\t%s:%d\t\"%s\"\t%s\n",
				k.ID, EscapePath(k.Origin.File), k.Origin.Line, escapeQuoted(k.Desc), k.Estado)
		}
		return b.String(), nil
	case "json":
		return marshalIndent(keyJSONList(keys))
	case "toon":
		return formatTOON(keys), nil
	default:
		return "", fmt.Errorf("formato desconocido %q", format)
	}
}

// FormatFind formatea resultados de búsqueda.
func FormatFind(keys []*Key, format string) (string, error) {
	switch format {
	case "", "plain":
		var b strings.Builder
		for _, k := range keys {
			fmt.Fprintf(&b, "%s\t%s:%d\t\"%s\"\n",
				k.ID, EscapePath(k.Origin.File), k.Origin.Line, escapeQuoted(k.Desc))
		}
		return b.String(), nil
	case "json":
		return marshalIndent(keyJSONList(keys))
	case "toon":
		return formatTOON(keys), nil
	default:
		return "", fmt.Errorf("formato desconocido %q", format)
	}
}

// FormatGet formatea la ficha completa de una key.
func FormatGet(k *Key, vars []Var, format string) (string, error) {
	switch format {
	case "", "plain":
		return formatGetPlain(k, vars), nil
	case "json":
		g := getJSON{
			ID:      k.ID,
			Desc:    k.Desc,
			File:    k.Origin.File,
			Line:    k.Origin.Line,
			Estado:  k.Estado,
			Fase:    k.Fase,
			Simbolo: k.Origin.Symbol,
			Notas:   k.Notas,
			Deps:    k.Deps,
			Assets:  k.Assets,
		}
		if len(vars) > 0 {
			g.Vars = make([]varJSON, 0, len(vars))
			for _, v := range vars {
				g.Vars = append(g.Vars, varJSON{Name: v.Name, Desc: v.Desc})
			}
		}
		return marshalIndent(g)
	default:
		return "", fmt.Errorf("formato desconocido %q", format)
	}
}

// FormatPath devuelve file:line del símbolo.
func FormatPath(k *Key) string {
	return fmt.Sprintf("%s:%d\n", EscapePath(k.Origin.File), k.Origin.Line)
}

type keysJSON struct {
	ID   string `json:"id"`
	File string `json:"file"`
	Line int    `json:"line"`
}

// FormatKeysPlain lista ID y origen sin desc.
func FormatKeysPlain(keys []*Key) string {
	var b strings.Builder
	for _, k := range keys {
		fmt.Fprintf(&b, "%s\t%s:%d\n", k.ID, EscapePath(k.Origin.File), k.Origin.Line)
	}
	return b.String()
}

// FormatKeysJSON lista ID y origen en JSON.
func FormatKeysJSON(keys []*Key) (string, error) {
	out := make([]keysJSON, 0, len(keys))
	for _, k := range keys {
		out = append(out, keysJSON{ID: k.ID, File: k.Origin.File, Line: k.Origin.Line})
	}
	return marshalIndent(out)
}

type treeNode struct {
	children map[string]*treeNode
	key      *Key
}

// FormatKeysTree imprime el árbol de prefijos de las keys.
func FormatKeysTree(keys []*Key) string {
	root := &treeNode{children: map[string]*treeNode{}}
	for _, k := range keys {
		node := root
		for _, seg := range strings.Split(k.ID, ".") {
			if node.children[seg] == nil {
				node.children[seg] = &treeNode{children: map[string]*treeNode{}}
			}
			node = node.children[seg]
		}
		node.key = k
	}

	var b strings.Builder
	var walk func(node *treeNode, depth int)
	walk = func(node *treeNode, depth int) {
		names := make([]string, 0, len(node.children))
		for name := range node.children {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			child := node.children[name]
			linea := strings.Repeat("  ", depth) + name
			if child.key != nil {
				linea += "  " + fmt.Sprintf("%s:%d", EscapePath(child.key.Origin.File), child.key.Origin.Line)
			}
			b.WriteString(linea)
			b.WriteString("\n")
			walk(child, depth+1)
		}
	}
	walk(root, 0)
	return b.String()
}

func formatGetPlain(k *Key, vars []Var) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Key: %s\n", k.ID)
	if k.Desc != "" {
		fmt.Fprintf(&b, "Desc: %s\n", k.Desc)
	}
	if k.Estado != "" {
		fmt.Fprintf(&b, "Estado: %s\n", k.Estado)
	}
	if k.Fase != "" {
		fmt.Fprintf(&b, "Fase: %s\n", k.Fase)
	}
	origen := fmt.Sprintf("%s:%d", EscapePath(k.Origin.File), k.Origin.Line)
	if k.Origin.Symbol != "" {
		origen += " (" + k.Origin.Symbol + ")"
	}
	fmt.Fprintf(&b, "Origen: %s\n", origen)
	if len(k.Deps) > 0 {
		fmt.Fprintf(&b, "Deps: %s\n", strings.Join(k.Deps, ", "))
	}
	if len(k.Assets) > 0 {
		fmt.Fprintf(&b, "Assets: %s\n", strings.Join(k.Assets, ", "))
	}
	if len(k.Notas) > 0 {
		b.WriteString("Notas:\n")
		for _, n := range k.Notas {
			fmt.Fprintf(&b, "  - %s\n", n)
		}
	}
	if len(vars) > 0 {
		b.WriteString("Variables:\n")
		for _, v := range vars {
			fmt.Fprintf(&b, "  - %s: %s\n", v.Name, v.Desc)
		}
	}
	return b.String()
}

func keyJSONList(keys []*Key) []keyJSON {
	out := make([]keyJSON, 0, len(keys))
	for _, k := range keys {
		out = append(out, keyJSON{
			ID:     k.ID,
			File:   k.Origin.File,
			Line:   k.Origin.Line,
			Desc:   k.Desc,
			Estado: k.Estado,
		})
	}
	return out
}

func marshalIndent(v any) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b) + "\n", nil
}

func formatTOON(keys []*Key) string {
	var b strings.Builder
	fmt.Fprintf(&b, "keys[%d]{id,file,line,desc,estado}:\n", len(keys))
	for _, k := range keys {
		fmt.Fprintf(&b, "  %s,%s,%d,\"%s\",%s\n",
			toonField(k.ID), toonField(k.Origin.File), k.Origin.Line,
			escapeQuoted(k.Desc), toonField(k.Estado))
	}
	return b.String()
}

var quotedEscaper = strings.NewReplacer(
	`\`, `\\`,
	`"`, `\"`,
	"\t", `\t`,
	"\n", `\n`,
	"\r", `\r`,
)

func escapeQuoted(s string) string {
	return quotedEscaper.Replace(s)
}

var pathEscaper = strings.NewReplacer(
	`\`, `\\`,
	"\t", `\t`,
	"\n", `\n`,
	"\r", `\r`,
)

// EscapePath escapa los caracteres que romperían la salida de una línea:
// backslash, tab, newline y carriage return.
func EscapePath(s string) string {
	return pathEscaper.Replace(s)
}

func toonField(s string) string {
	if s == "" {
		return ""
	}
	for _, r := range s {
		if (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') ||
			(r >= '0' && r <= '9') || r == '_' || r == '-' || r == '.' || r == '/' {
			continue
		}
		return `"` + escapeQuoted(s) + `"`
	}
	return s
}
