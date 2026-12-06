package index

import (
	"fmt"
	"sort"
	"strings"
)

// Aggregate une los FileModel en un ProjectModel aplicando las reglas de la
// etapa 4 (§6.1): D007, D009, D017 y D106. No recibe taxonomía.
//
// Los diagnósticos del parser quedan intactos en cada FileModel; aquí solo se
// devuelven los propios de esta etapa.
func Aggregate(files map[string]*FileModel) (*ProjectModel, []Diagnostic) {
	p := &ProjectModel{
		Files: files,
		Keys:  map[string]*Key{},
	}

	fileNames := make([]string, 0, len(files))
	for name := range files {
		fileNames = append(fileNames, name)
	}
	sort.Strings(fileNames)

	winners := map[string]*Key{}
	winnerFile := map[string]string{}
	loserFiles := map[string]map[string]bool{}

	var d007, d009, d017, d106 []Diagnostic

	// D007: gana la primera ocurrencia por (archivo, línea).
	for _, fname := range fileNames {
		fm := files[fname]
		if fm == nil {
			continue
		}
		idx := make([]int, len(fm.Keys))
		for i := range fm.Keys {
			idx[i] = i
		}
		sort.SliceStable(idx, func(i, j int) bool {
			a, b := fm.Keys[idx[i]], fm.Keys[idx[j]]
			if a.Origin.Line != b.Origin.Line {
				return a.Origin.Line < b.Origin.Line
			}
			return a.ID < b.ID
		})
		for _, i := range idx {
			k := &fm.Keys[i]
			if w, ok := winners[k.ID]; ok {
				d007 = append(d007, Diagnostic{
					Code:     "D007",
					Severity: Error,
					File:     k.Origin.File,
					Line:     k.Origin.Line,
					Message: fmt.Sprintf("key %q duplicada (ya declarada en %s:%d)",
						k.ID, w.Origin.File, w.Origin.Line),
				})
				if fname != winnerFile[k.ID] {
					if loserFiles[fname] == nil {
						loserFiles[fname] = map[string]bool{}
					}
					loserFiles[fname][k.ID] = true
				}
				continue
			}
			winners[k.ID] = k
			winnerFile[k.ID] = fname
		}
	}
	p.Keys = winners

	ids := make([]string, 0, len(winners))
	for id := range winners {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	// Grafo de dependencias entre keys existentes (D009 + insumo de D106).
	adj := map[string][]string{}
	aristas := 0
	for _, id := range ids {
		k := winners[id]
		seen := map[string]bool{}
		deps := make([]string, 0, len(k.Deps))
		for _, dep := range k.Deps {
			if winners[dep] == nil {
				d009 = append(d009, Diagnostic{
					Code:     "D009",
					Severity: Error,
					File:     k.Origin.File,
					Line:     k.Origin.Line,
					Message:  fmt.Sprintf("dependencia %q de %q no existe", dep, id),
				})
				continue
			}
			if !seen[dep] {
				seen[dep] = true
				deps = append(deps, dep)
			}
		}
		sort.Strings(deps)
		adj[id] = deps
		aristas += len(deps)
	}

	// D017 y aplanado de vars/assets.
	var vars []Var
	var assets []Asset
	for _, fname := range fileNames {
		fm := files[fname]
		if fm == nil {
			continue
		}
		vidx := make([]int, len(fm.Vars))
		for i := range fm.Vars {
			vidx[i] = i
		}
		sort.SliceStable(vidx, func(i, j int) bool {
			a, b := fm.Vars[vidx[i]].Origin, fm.Vars[vidx[j]].Origin
			if a.Line != b.Line {
				return a.Line < b.Line
			}
			return fm.Vars[vidx[i]].Name < fm.Vars[vidx[j]].Name
		})
		for _, i := range vidx {
			v := fm.Vars[i]
			if loserFiles[fname][v.KeyID] {
				continue
			}
			if winners[v.KeyID] == nil {
				d017 = append(d017, Diagnostic{
					Code:     "D017",
					Severity: Error,
					File:     v.Origin.File,
					Line:     v.Origin.Line,
					Message:  fmt.Sprintf("var %q referencia key inexistente %q", v.Name, v.KeyID),
				})
				continue
			}
			vars = append(vars, v)
		}

		aidx := make([]int, len(fm.Assets))
		for i := range fm.Assets {
			aidx[i] = i
		}
		sort.SliceStable(aidx, func(i, j int) bool {
			a, b := fm.Assets[aidx[i]].Origin, fm.Assets[aidx[j]].Origin
			if a.Line != b.Line {
				return a.Line < b.Line
			}
			return fm.Assets[aidx[i]].Path < fm.Assets[aidx[j]].Path
		})
		for _, i := range aidx {
			a := fm.Assets[i]
			if loserFiles[fname][a.KeyID] {
				continue
			}
			if winners[a.KeyID] == nil {
				continue
			}
			assets = append(assets, a)
		}
	}
	sort.SliceStable(vars, func(i, j int) bool {
		if vars[i].Origin.File != vars[j].Origin.File {
			return vars[i].Origin.File < vars[j].Origin.File
		}
		if vars[i].Origin.Line != vars[j].Origin.Line {
			return vars[i].Origin.Line < vars[j].Origin.Line
		}
		return vars[i].Name < vars[j].Name
	})
	sort.SliceStable(assets, func(i, j int) bool {
		if assets[i].Origin.File != assets[j].Origin.File {
			return assets[i].Origin.File < assets[j].Origin.File
		}
		if assets[i].Origin.Line != assets[j].Origin.Line {
			return assets[i].Origin.Line < assets[j].Origin.Line
		}
		return assets[i].Path < assets[j].Path
	})

	// D106: un ciclo por componente fuertemente conexa no trivial.
	if aristas > 0 {
		for _, comp := range nontrivialComponents(ids, adj) {
			cycle := findCycle(comp, adj)
			if len(cycle) == 0 {
				continue
			}
			k := winners[cycle[0]]
			d106 = append(d106, Diagnostic{
				Code:     "D106",
				Severity: Warning,
				File:     k.Origin.File,
				Line:     k.Origin.Line,
				Message:  "ciclo de dependencias: " + strings.Join(append(cycle, cycle[0]), " → "),
			})
		}
	}

	p.Vars = vars
	p.Assets = assets
	p.Keys = winners

	diags := make([]Diagnostic, 0, len(d007)+len(d009)+len(d017)+len(d106))
	diags = append(diags, d007...)
	diags = append(diags, d009...)
	diags = append(diags, d017...)
	diags = append(diags, d106...)
	return p, diags
}

func nontrivialComponents(nodes []string, adj map[string][]string) [][]string {
	index := 0
	indices := map[string]int{}
	low := map[string]int{}
	onStack := map[string]bool{}
	var stack []string
	var comps [][]string

	var visit func(string)
	visit = func(u string) {
		indices[u] = index
		low[u] = index
		index++
		stack = append(stack, u)
		onStack[u] = true
		for _, v := range adj[u] {
			if _, ok := indices[v]; !ok {
				visit(v)
				if low[v] < low[u] {
					low[u] = low[v]
				}
			} else if onStack[v] && indices[v] < low[u] {
				low[u] = indices[v]
			}
		}
		if low[u] == indices[u] {
			var comp []string
			for {
				n := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				onStack[n] = false
				comp = append(comp, n)
				if n == u {
					break
				}
			}
			comps = append(comps, comp)
		}
	}
	for _, n := range nodes {
		if _, ok := indices[n]; !ok {
			visit(n)
		}
	}

	out := comps[:0]
	for _, comp := range comps {
		min := comp[0]
		for _, n := range comp[1:] {
			if n < min {
				min = n
			}
		}
		if len(comp) > 1 || containsString(adj[min], min) {
			out = append(out, comp)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return compMin(out[i]) < compMin(out[j]) })
	return out
}

func findCycle(comp []string, adj map[string][]string) []string {
	members := map[string]bool{}
	for _, n := range comp {
		members[n] = true
	}
	start := compMin(comp)

	var stack []string
	onStack := map[string]int{}
	visited := map[string]bool{}

	var dfs func(string) []string
	dfs = func(u string) []string {
		visited[u] = true
		onStack[u] = len(stack)
		stack = append(stack, u)
		for _, v := range adj[u] {
			if !members[v] {
				continue
			}
			if pos, ok := onStack[v]; ok {
				return append([]string{}, stack[pos:]...)
			}
			if !visited[v] {
				if cyc := dfs(v); len(cyc) > 0 {
					return cyc
				}
			}
		}
		delete(onStack, u)
		stack = stack[:len(stack)-1]
		return nil
	}

	cyc := dfs(start)
	if len(cyc) == 0 {
		return nil
	}
	min := 0
	for i := range cyc {
		if cyc[i] < cyc[min] {
			min = i
		}
	}
	return append(append([]string{}, cyc[min:]...), cyc[:min]...)
}

func compMin(comp []string) string {
	min := comp[0]
	for _, n := range comp[1:] {
		if n < min {
			min = n
		}
	}
	return min
}

func containsString(xs []string, s string) bool {
	for _, x := range xs {
		if x == s {
			return true
		}
	}
	return false
}
