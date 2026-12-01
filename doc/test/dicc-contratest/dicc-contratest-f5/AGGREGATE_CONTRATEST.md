# Contratest adversarial — dicc v5, fase 5 (agregado)

Copia de trabajo: `/tmp/dicc-contratest-f5` (repositorio original intacto).
Fecha: 2026-11-30.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f5 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f5
cd /tmp/dicc-contratest-f5
go build ./... && go vet ./... && go test ./...        # gate base: ok
go test ./internal/index -run 'TestAggCT' -v           # contratest
go test ./internal/index -run 'TestAggCT' -skip 'TestAggCT_BugNilFileModel'
go test ./... -skip 'TestAggCT_BugNilFileModel'
```

- Tests de contratest: **25** funciones en `internal/index/aggregate_contratest_test.go`, **60** entradas `=== RUN` con subtests.
- Con bugs incluidos: **1 test falla** (`TestAggCT_BugNilFileModel`).
- Excluyendo ese test: `ok dicc/internal/index`; gate completo con `-skip` verde.
- `go vet ./...`: limpio.
- No se modificó producción; solo se agregó `aggregate_contratest_test.go`.
- **No se encontraron desvaciones funcionales de §6.1** en la matriz A–O ni en los extras. El único hallazgo es robustez con entrada `nil` no definida por la spec.

## 2. Hallazgos por severidad

### Bajo

#### B1. `Aggregate` panica con una entrada `*FileModel` nil

- Spec: §6.1 no define el comportamiento para `map[string]*FileModel` con valor nil; el foco de robustez sí pide detectar panics/nil derefs.
- Fixture mínimo:
```go
p, diags := Aggregate(map[string]*FileModel{"a.go": nil})
```
- Esperado (robustez): no panicar; tratar la entrada nil como vacía o documentar la restricción.
- Real: panic `runtime error: invalid memory address or nil pointer dereference` al evaluar `len(fm.Keys)`.
- Repro: `go test ./internal/index -run TestAggCT_BugNilFileModel -v`
- Fix sugerido (sin aplicar): al inicio del recorrido, `if fm == nil { continue }` (o devolver error/ignorar con documento). No cambia ninguna regla de §6.1.

## 3. Ambigüedades de la spec (no bugs confirmados)

1. **`FileModel.Path` vs clave del mapa vs `Origin.File`.** El código ordena y elige ganadores por la **clave del mapa**, usa `Origin.File` en mensajes/orígenes y en el orden final de `Vars`/`Assets`, y marca perdedores por clave del mapa. Sondas reales:
   - mapa `a.go` con `Path=z.go`, `z.go` con `Path=a.go`: gana la entrada de mapa `a.go` (`Origin z.go:2`), no la de `Path` `a.go`.
   - mapa `a.go` con `Origin=z.go`, `z.go` con `Origin=a.go`: gana la clave de mapa `a.go` (`Origin z.go:2`).
   La spec dice “archivos ordenados por ruta” sin definir si ruta = clave del mapa, `Path` u `Origin.File`.
2. **Orden de D009.** Se emiten por ID de key ordenado, no por `(File, Line)`. Sonda con `Z` línea 9 y `A` línea 1: D009 de `A` primero. §5.4 ordena en `Check`; `Aggregate` devuelve orden de etapa.
3. **Duplicado con misma `(File, Line)` y distinto ID.** No hay diagnóstico ni conflicto; cada ID se trata por separado.
4. **Duplicado con misma `(File, Line)` y mismo ID.** Gana la primera en el slice de entrada; la spec no define desempate.
5. **`Var` con `KeyID` vacío.** Produce `D017`: `var "vacia" referencia key inexistente ""`. No hay key vacía en un modelo parser real; se documenta.
6. **`Vars`/`Assets` con misma `(File, Line)` y mismo nombre/path.** Se conservan ambos; el orden entre ellos es el de entrada (estable). La spec fija desempate por nombre/path, pero no el caso de igualdad total.
7. **D106 con varios ciclos posibles en una SCC.** La decisión fija define el algoritmo (DFS desde el menor con adyacencia alfabética, primer back-edge, rotado); el código lo sigue. Sondas: `A` con deps `A,B` y `B→A` reporta `A → A`; `A→B, B→C, C→B` reporta `B → C → B`.
8. **IDs case-sensitive.** `K` y `k` son keys distintas; la spec no define folding.

## 4. Casos que pasaron (evidencia)

- **A D007 entre archivos:** gana `a.go:10`; D007 en `b.go:5` con mensaje exacto; `vB`/`y.png` descartados; `MISS` no produce D009; `vA`/`x.png` conservados.
- **B D007 intra-archivo:** gana línea 20; D007 en 30 cita 20; `vD` conservada.
- **C attachment en tercer archivo:** `vC` con `KeyID=K` sin key en `c.go` se conserva.
- **D D009 repetido:** dos D009 idénticos en el origen de `A`.
- **E D017:** solo `buena`; D017 exacto en el origen de `mala`.
- **F/G/H D106:** `A→B→A`, `A→A`, `A→B→C→A` con origen y severidad correctos.
- **I D106 rotación:** `A→B, B→C, C→B` → `B → C → B`, origen `B`.
- **J dos SCCs:** `A↔B` y `C↔D` → dos D106 en orden A, C.
- **K dep inexistente:** solo D009, sin D106.
- **L flatten:** `Vars=[v0,v2,v1]`, `Assets=[a2.png,a1.png]`.
- **M parser intacto:** FileModel con D005 sigue con D005; `ProjectModel.Files` conserva el puntero; Aggregate devuelve 0 diagnósticos.
- **N determinismo:** mismos IDs, vars, assets y diagnósticos con mapas construidos en distinto orden.
- **O robustez:** `nil`/mapa vacío/FileModel con slices nil/deps nil → sin panic, `Keys` no nil, 0 diagnósticos.
- **Extras D007:** gana el archivo aunque su línea sea mayor; múltiples perdedores citan la misma ganadora; perdedor con key propia conserva solo los attachments de esa key; deps de perdedores ignoradas; IDs case-sensitive; duplicado intra-archivo conserva attachments; llaves desordenadas se ordenan por línea.
- **Extras D009:** deps existentes duplicadas sin diagnóstico; self-dep existente → D106; dep a key ganadora sin D009.
- **Extras D017:** var en archivo perdedor con key perdedora silenciosa; var en perdedor con otra key válida conservada; var en perdedor con key inexistente → D017; var en tercer archivo conservada; var con key vacía documentada.
- **Extras D106:** self-loop + ciclo; dos SCCs rotadas; deps duplicadas; missing dentro de ciclo; self + missing.
- **Extras flatten:** empates por nombre/path; assets con key inexistente omitidos en silencio; assets en tercer archivo conservados; attachments de perdedor con otra key conservados.
- **Invariantes:** `Files` intacto; `Diagnostics` del parser intactos; slices de entrada sin mutar; `p.Keys` apunta a los elementos originales; solo D007/D009/D017/D106; severidades correctas.

## 5. Tests dejados en la copia

- `/tmp/dicc-contratest-f5/internal/index/aggregate_contratest_test.go` — matriz A–O, extras, sondas y regresión del bug B1.
- Test que falla intencionadamente: `TestAggCT_BugNilFileModel`.
