package index

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"path"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	minSegmentos    = 4
	maxSegmento     = 64
	directivePrefix = "//dicc:"
	embedPrefix     = "//go:embed"
)

var segmentosReservados = func() map[string]bool {
	m := map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true}
	for i := 1; i <= 9; i++ {
		m[fmt.Sprintf("COM%d", i)] = true
		m[fmt.Sprintf("LPT%d", i)] = true
	}
	return m
}()

type directive struct {
	name string
	args string
	line int
}

type directiveGroup struct {
	dirs    []directive
	pos     token.Pos
	endLine int
}

type declNode struct {
	pos    token.Pos
	end    token.Pos
	line   int
	symbol string
}

type keyBlock struct {
	key        Key
	assoc      *declNode
	keyLine    int
	seenDesc   bool
	seenEstado bool
	seenFase   bool
}

type parseState struct {
	fm     *FileModel
	rel    string
	embeds []string
	blocks []*keyBlock
}

// ParseFile lee y parsea un .go. El error es solo de lectura/stat; el resto
// del resultado viaja en FileModel.Diagnostics.
func ParseFile(absPath, relPath string) (*FileModel, error) {
	src, err := os.ReadFile(absPath)
	if err != nil {
		return nil, err
	}
	fi, err := os.Stat(absPath)
	if err != nil {
		return nil, err
	}
	return parseFile(absPath, relPath, fi, src)
}

// parseFile usa el stat y el contenido ya obtenidos por el llamador. Si alguno
// falta, lo obtiene. Evita la segunda lectura/stat del pipeline.
func parseFile(absPath, relPath string, fi os.FileInfo, src []byte) (*FileModel, error) {
	if src == nil {
		var err error
		src, err = os.ReadFile(absPath)
		if err != nil {
			return nil, err
		}
	}
	if fi == nil {
		var err error
		fi, err = os.Stat(absPath)
		if err != nil {
			return nil, err
		}
	}

	fm := &FileModel{Path: relPath}
	sum := sha256.Sum256(src)
	fm.Hash = hex.EncodeToString(sum[:])
	fm.MTime = fi.ModTime().UnixNano()
	fm.Size = fi.Size()

	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, relPath, src, parser.ParseComments|parser.SkipObjectResolution)
	lineOf := func(p token.Pos) int { return fset.PositionFor(p, false).Line }
	if err != nil {
		line := 0
		detail := err.Error()
		if el, ok := err.(scanner.ErrorList); ok && len(el) > 0 {
			line = el[0].Pos.Line
			if file != nil {
				if tf := fset.File(file.Pos()); tf != nil {
					off := el[0].Pos.Offset
					if off >= 0 && off <= tf.Size() {
						line = tf.PositionFor(tf.Pos(off), false).Line
					}
				}
			}
			detail = el[0].Msg
		}
		fm.Diagnostics = append(fm.Diagnostics, Diagnostic{
			Code:     "D018",
			Severity: Error,
			File:     relPath,
			Line:     line,
			Message:  "archivo Go no parseable: " + detail,
		})
		return fm, nil
	}

	st := &parseState{fm: fm, rel: relPath}

	var groups []directiveGroup
	for _, cg := range file.Comments {
		var ds []directive
		for _, c := range cg.List {
			text := c.Text
			if !strings.HasPrefix(text, directivePrefix) {
				continue
			}
			rest := text[len(directivePrefix):]
			name := rest
			args := ""
			if i := strings.IndexByte(rest, ' '); i >= 0 {
				name = rest[:i]
				args = strings.TrimSpace(rest[i+1:])
			}
			ds = append(ds, directive{name: name, args: args, line: lineOf(c.Slash)})
		}
		if len(ds) > 0 {
			fm.Directives += len(ds)
			groups = append(groups, directiveGroup{
				dirs:    ds,
				pos:     cg.Pos(),
				endLine: lineOf(cg.End()),
			})
		}
	}

	for _, cg := range file.Comments {
		for _, c := range cg.List {
			text := c.Text
			if !strings.HasPrefix(text, embedPrefix) {
				continue
			}
			rest := text[len(embedPrefix):]
			if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
				continue
			}
			for _, pat := range splitEmbedPatterns(rest) {
				if path.IsAbs(pat) {
					st.embeds = append(st.embeds, path.Clean(pat))
					continue
				}
				st.embeds = append(st.embeds, path.Clean(path.Join(path.Dir(relPath), pat)))
			}
		}
	}

	byStart := make(map[int][]declNode)
	addNode := func(n declNode) {
		byStart[n.line] = append(byStart[n.line], n)
	}

	ast.Inspect(file, func(n ast.Node) bool {
		switch d := n.(type) {
		case *ast.FuncDecl:
			addNode(declNode{pos: d.Pos(), end: d.End(), line: lineOf(d.Pos()), symbol: funcSymbol(d)})
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				return true
			}
			if d.Lparen.IsValid() {
				for _, s := range d.Specs {
					if sym := specSymbol(s); sym != "" {
						addNode(declNode{pos: s.Pos(), end: s.End(), line: lineOf(s.Pos()), symbol: sym})
					}
				}
			} else if len(d.Specs) == 1 {
				if sym := specSymbol(d.Specs[0]); sym != "" {
					addNode(declNode{pos: d.Pos(), end: d.End(), line: lineOf(d.Pos()), symbol: sym})
				}
			}
			for _, s := range d.Specs {
				ts, ok := s.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if st, ok := ts.Type.(*ast.StructType); ok {
					for _, f := range st.Fields.List {
						name := fieldName(f)
						if name == "" {
							continue
						}
						addNode(declNode{pos: f.Pos(), end: f.End(), line: lineOf(f.Pos()), symbol: ts.Name.Name + "." + name})
					}
				}
				if it, ok := ts.Type.(*ast.InterfaceType); ok {
					for _, m := range it.Methods.List {
						if len(m.Names) == 0 {
							continue
						}
						name := m.Names[0].Name
						addNode(declNode{pos: m.Pos(), end: m.End(), line: lineOf(m.Pos()), symbol: name})
					}
				}
			}
		}
		return true
	})

	for _, g := range groups {
		assoc, hasAssoc := associated(g.endLine, byStart)

		firstKey := -1
		for i, d := range g.dirs {
			if d.name == "key" {
				firstKey = i
				break
			}
		}

		if firstKey < 0 {
			st.processGroup(&g, nil, -1, assoc, hasAssoc)
			continue
		}

		kd := g.dirs[firstKey]
		if kd.args == "" {
			st.diag("D005", Error, kd.line, directivaRequiereArg("key"))
			st.processGroup(&g, nil, firstKey, assoc, hasAssoc)
			continue
		}
		if dg, ok := validateKeyID(kd.args); !ok {
			dg.File = relPath
			dg.Line = kd.line
			fm.Diagnostics = append(fm.Diagnostics, dg)
			continue
		}

		kb := &keyBlock{key: Key{ID: kd.args}, keyLine: kd.line}
		if hasAssoc {
			kb.key.Origin = Origin{File: relPath, Symbol: assoc.symbol, Line: assoc.line}
			a := assoc
			kb.assoc = &a
		} else {
			kb.key.Origin = Origin{File: relPath, Line: kd.line}
			st.diag("D006", Error, kd.line, directivaSinSimbolo("key"))
		}
		st.blocks = append(st.blocks, kb)

		st.processGroup(&g, kb, firstKey, assoc, hasAssoc)

		if !kb.seenDesc {
			st.diag("D008", Error, kd.line, fmt.Sprintf("key %q sin dicc:desc", kb.key.ID))
		}
		fm.Keys = append(fm.Keys, kb.key)
	}

	return fm, nil
}

func (st *parseState) processGroup(g *directiveGroup, blk *keyBlock, firstKey int, assoc declNode, hasAssoc bool) {
	for i, d := range g.dirs {
		if i == firstKey {
			continue
		}
		switch d.name {
		case "key":
			st.diag("D015", Error, d.line, directivaRepetida("key"))
		case "desc":
			if blk == nil {
				st.diag("D014", Error, d.line, directivaFueraDeBloque("desc"))
				continue
			}
			if blk.seenDesc {
				st.diag("D015", Error, d.line, directivaRepetida("desc"))
				continue
			}
			blk.seenDesc = true
			blk.key.Desc = d.args
			if d.args == "" {
				st.diag("D101", Warning, d.line, fmt.Sprintf("dicc:desc vacía en key %q", blk.key.ID))
			} else if n := utf8.RuneCountInString(d.args); n < 10 {
				st.diag("D102", Warning, d.line, fmt.Sprintf("dicc:desc muy corta en key %q (%d caracteres)", blk.key.ID, n))
			}
		case "estado":
			if d.args == "" {
				st.diag("D005", Error, d.line, directivaRequiereArg("estado"))
				continue
			}
			if blk == nil {
				st.diag("D014", Error, d.line, directivaFueraDeBloque("estado"))
				continue
			}
			if blk.seenEstado {
				st.diag("D015", Error, d.line, directivaRepetida("estado"))
				continue
			}
			blk.seenEstado = true
			blk.key.Estado = d.args
			if !estadoValido(d.args) {
				st.diag("D107", Warning, d.line, fmt.Sprintf("estado %q no reconocido en key %q", d.args, blk.key.ID))
			}
		case "fase":
			if d.args == "" {
				st.diag("D005", Error, d.line, directivaRequiereArg("fase"))
				continue
			}
			if blk == nil {
				st.diag("D014", Error, d.line, directivaFueraDeBloque("fase"))
				continue
			}
			if blk.seenFase {
				st.diag("D015", Error, d.line, directivaRepetida("fase"))
				continue
			}
			blk.seenFase = true
			blk.key.Fase = d.args
		case "nota":
			if d.args == "" {
				st.diag("D005", Error, d.line, directivaRequiereArg("nota"))
				continue
			}
			if blk == nil {
				st.diag("D014", Error, d.line, directivaFueraDeBloque("nota"))
				continue
			}
			blk.key.Notas = append(blk.key.Notas, d.args)
		case "deps":
			if d.args == "" {
				st.diag("D005", Error, d.line, directivaRequiereArg("deps"))
				continue
			}
			if blk == nil {
				st.diag("D014", Error, d.line, directivaFueraDeBloque("deps"))
				continue
			}
			for _, item := range strings.Split(d.args, ",") {
				item = strings.TrimSpace(item)
				if item != "" {
					blk.key.Deps = append(blk.key.Deps, item)
				}
			}
		case "asset":
			if d.args == "" {
				st.diag("D005", Error, d.line, directivaRequiereArg("asset"))
				continue
			}
			if blk == nil {
				st.diag("D014", Error, d.line, directivaFueraDeBloque("asset"))
				continue
			}
			p := resolveAssetPath(st.rel, d.args)
			blk.key.Assets = append(blk.key.Assets, p)
			embedded := matchEmbed(p, st.embeds)
			origin := Origin{File: st.rel, Line: d.line}
			if hasAssoc {
				origin.Symbol = assoc.symbol
			}
			st.fm.Assets = append(st.fm.Assets, Asset{Path: p, KeyID: blk.key.ID, Embedded: embedded, Origin: origin})
			if !embedded {
				st.diag("D105", Warning, d.line, fmt.Sprintf("asset %q sin //go:embed en %s", p, st.rel))
			}
		case "var":
			st.processVar(g, d, blk, assoc, hasAssoc)
		default:
			st.diag("D004", Error, d.line, directivaDesconocida(d.name))
		}
	}
}

func (st *parseState) processVar(g *directiveGroup, d directive, blk *keyBlock, assoc declNode, hasAssoc bool) {
	if d.args == "" {
		st.diag("D005", Error, d.line, directivaRequiereArg("var"))
		return
	}

	id, name, desc, explicit := splitVarArgs(d.args)
	if explicit {
		if dg, ok := validateKeyID(id); !ok {
			dg.File = st.rel
			dg.Line = d.line
			st.fm.Diagnostics = append(st.fm.Diagnostics, dg)
			return
		}
	}
	if name == "" {
		st.diag("D005", Error, d.line, directivaRequiereArg("var"))
		return
	}

	parent := ""
	hasParent := false
	switch {
	case explicit:
		parent, hasParent = id, true
	case blk != nil:
		parent, hasParent = blk.key.ID, true
	default:
		if vb := innermostContaining(g.pos, st.blocks); vb != nil {
			parent, hasParent = vb.key.ID, true
		}
	}

	if !hasAssoc {
		st.diag("D006", Error, d.line, directivaSinSimbolo("var"))
	}
	if !hasParent {
		st.diag("D014", Error, d.line, directivaFueraDeBloque("var"))
		return
	}

	origin := Origin{File: st.rel, Line: d.line}
	if hasAssoc {
		origin.Symbol = assoc.symbol
		origin.Line = assoc.line
	}

	st.fm.Vars = append(st.fm.Vars, Var{KeyID: parent, Name: name, Desc: desc, Origin: origin})
}

func (st *parseState) diag(code string, sev Severity, line int, msg string) {
	st.fm.Diagnostics = append(st.fm.Diagnostics, Diagnostic{
		Code:     code,
		Severity: sev,
		File:     st.rel,
		Line:     line,
		Message:  msg,
	})
}

func associated(endLine int, byStart map[int][]declNode) (declNode, bool) {
	cands := byStart[endLine+1]
	if len(cands) == 0 {
		return declNode{}, false
	}
	best := cands[0]
	for _, c := range cands[1:] {
		bs, cs := int64(best.end-best.pos), int64(c.end-c.pos)
		if cs > bs || (cs == bs && c.pos < best.pos) {
			best = c
		}
	}
	return best, best.symbol != ""
}

func innermostContaining(pos token.Pos, blocks []*keyBlock) *keyBlock {
	var best *keyBlock
	var bestSpan int64
	for _, b := range blocks {
		if b.assoc == nil {
			continue
		}
		if b.assoc.pos <= pos && pos <= b.assoc.end {
			span := int64(b.assoc.end - b.assoc.pos)
			if best == nil || span < bestSpan || (span == bestSpan && b.assoc.pos > best.assoc.pos) {
				best = b
				bestSpan = span
			}
		}
	}
	return best
}

func funcSymbol(fd *ast.FuncDecl) string {
	if fd.Recv != nil && len(fd.Recv.List) > 0 {
		return recvTypeName(fd.Recv.List[0].Type) + "." + fd.Name.Name
	}
	return fd.Name.Name
}

func recvTypeName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return recvTypeName(t.X)
	case *ast.ParenExpr:
		return recvTypeName(t.X)
	case *ast.Ident:
		return t.Name
	case *ast.IndexExpr:
		return recvTypeName(t.X)
	case *ast.IndexListExpr:
		return recvTypeName(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	}
	return ""
}

func specSymbol(s ast.Spec) string {
	switch sp := s.(type) {
	case *ast.TypeSpec:
		return sp.Name.Name
	case *ast.ValueSpec:
		if len(sp.Names) > 0 {
			return sp.Names[0].Name
		}
	}
	return ""
}

func fieldName(f *ast.Field) string {
	if len(f.Names) > 0 {
		return f.Names[0].Name
	}
	return exprName(f.Type)
}

func exprName(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return exprName(t.X)
	case *ast.SelectorExpr:
		return t.Sel.Name
	case *ast.IndexExpr:
		return exprName(t.X)
	case *ast.IndexListExpr:
		return exprName(t.X)
	}
	return ""
}

func validateKeyID(key string) (Diagnostic, bool) {
	segs := strings.Split(key, ".")
	for _, s := range segs {
		if !validSegment(s) {
			return Diagnostic{
				Code:     "D001",
				Severity: Error,
				Message:  fmt.Sprintf("segmento inválido %q en key %q", s, key),
			}, false
		}
	}
	for _, s := range segs {
		if utf8.RuneCountInString(s) > maxSegmento {
			return Diagnostic{
				Code:     "D003",
				Severity: Error,
				Message:  fmt.Sprintf("segmento %q excede 64 caracteres", s),
			}, false
		}
	}
	if len(segs) < minSegmentos {
		return Diagnostic{
			Code:     "D002",
			Severity: Error,
			Message:  fmt.Sprintf("key %q tiene %d segmentos, mínimo 4", key, len(segs)),
		}, false
	}
	return Diagnostic{}, true
}

func validSegment(s string) bool {
	if s == "" {
		return false
	}
	c := s[0]
	if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z') {
		return false
	}
	for i := 1; i < len(s); i++ {
		c := s[i]
		if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
			return false
		}
	}
	return !segmentosReservados[strings.ToUpper(s)]
}

func estadoValido(v string) bool {
	for _, e := range EstadosValidos {
		if v == e {
			return true
		}
	}
	return false
}

func splitVarArgs(args string) (id, name, desc string, explicit bool) {
	i := 0
	for i < len(args) && args[i] != ' ' && args[i] != '\t' {
		i++
	}
	tok := args[:i]
	rest := strings.TrimLeft(args[i:], " \t")
	if strings.Contains(tok, ".") {
		j := 0
		for j < len(rest) && rest[j] != ' ' && rest[j] != '\t' {
			j++
		}
		return tok, rest[:j], strings.TrimSpace(rest[j:]), true
	}
	return "", tok, strings.TrimSpace(rest), false
}

func resolveAssetPath(rel, arg string) string {
	if path.IsAbs(arg) {
		return path.Clean(arg)
	}
	return path.Clean(path.Join(path.Dir(rel), arg))
}

func splitEmbedPatterns(args string) []string {
	var out []string
	for i := 0; i < len(args); {
		for i < len(args) && (args[i] == ' ' || args[i] == '\t') {
			i++
		}
		if i >= len(args) {
			break
		}
		if strings.HasPrefix(args[i:], "all:") {
			i += len("all:")
		}
		if i < len(args) && (args[i] == '"' || args[i] == '`') {
			q := args[i]
			j := i + 1
			for j < len(args) && args[j] != q {
				j++
			}
			end := j + 1
			if end > len(args) {
				end = len(args)
			}
			raw := args[i:end]
			if u, err := strconv.Unquote(raw); err == nil {
				out = append(out, u)
			} else {
				out = append(out, strings.Trim(raw, "\"`"))
			}
			i = end
			continue
		}
		j := i
		for j < len(args) && args[j] != ' ' && args[j] != '\t' {
			j++
		}
		out = append(out, args[i:j])
		i = j
	}
	return out
}

func matchEmbed(asset string, patterns []string) bool {
	for _, pat := range patterns {
		if pat == "." {
			if !path.IsAbs(asset) && asset != ".." && !strings.HasPrefix(asset, "../") {
				return true
			}
			continue
		}
		if pat == asset {
			return true
		}
		if ok, err := path.Match(pat, asset); err == nil && ok {
			return true
		}
		if !hasGlobMeta(pat) && strings.HasPrefix(asset, pat+"/") {
			return true
		}
	}
	return false
}

func hasGlobMeta(s string) bool {
	return strings.ContainsAny(s, "*?[")
}

func directivaRepetida(nombre string) string {
	return fmt.Sprintf("directiva %q repetida", nombre)
}

func directivaRequiereArg(nombre string) string {
	return fmt.Sprintf("directiva %q requiere argumento", nombre)
}

func directivaDesconocida(nombre string) string {
	return fmt.Sprintf("directiva desconocida %q", nombre)
}

func directivaSinSimbolo(nombre string) string {
	return fmt.Sprintf("directiva %q sin símbolo Go asociado en la línea siguiente", nombre)
}

func directivaFueraDeBloque(nombre string) string {
	return fmt.Sprintf("directiva %q fuera de un bloque dicc:key", nombre)
}
