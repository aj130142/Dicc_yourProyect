# Contratest adversarial — dicc v5, fase 6 (validación)

Copia de trabajo: `/tmp/dicc-contratest-f6` (repositorio original intacto salvo este informe).
Fecha: 2026-11-30.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f6 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f6
cd /tmp/dicc-contratest-f6
go build ./... && go vet ./... && go test ./...        # gate base: ok
go test ./internal/index -run 'TestValCT' -v           # contratest
go test ./internal/index -run 'TestValCT' -skip 'TestValCT_BugNilKey'
go test ./... -skip 'TestValCT_BugNilKey'
```

- Tests de contratest: **18** funciones en `internal/index/validate_contratest_test.go`, **47** entradas `=== RUN` con subtests.
- Con bugs incluidos: **1 test falla** (`TestValCT_BugNilKey`).
- Excluyendo ese test: `ok dicc/internal/index`; gate completo con `-skip` verde.
- `go vet ./...`: limpio.
- No se modificó producción; solo se agregó `validate_contratest_test.go` en la copia.
- **No se encontraron desviaciones funcionales de §6.2** en la matriz A–M ni en los extras. El único hallazgo es robustez con `ProjectModel.Keys` conteniendo un `*Key` nil.

## 2. Hallazgos por severidad

### Bajo

#### B1. `Validate` panica con un `*Key` nil y key fuera de taxonomía

- Spec: §6.2 recorre `p.Keys` y, si `t.Contains` falla, usa `k.Origin`. No define `map[string]*Key` con valor nil; el foco de robustez sí pide detectar panics/nil derefs.
- Fixture mínimo:
```go
p := &ProjectModel{Keys: map[string]*Key{"X.Y.Z.W": nil}}
_ = Validate(p, taxCon("A.B.C"), t.TempDir())
```
- Esperado (robustez): no panicar; ignorar/documentar la entrada nil.
- Real: panic `runtime error: invalid memory address or nil pointer dereference` al evaluar `k.Origin` dentro del bloque `if !ok` de D013.
- Repro: `go test ./internal/index -run TestValCT_BugNilKey -v`
- Fix sugerido (sin aplicar): en el bucle de D013, `if k == nil { continue }` (o documentar que `ProjectModel.Keys` no admite valores nil). No cambia las reglas de §6.2.

## 3. Ambigüedades de la spec (no bugs confirmados)

1. **`Validate(p=nil, ...)` devuelve `nil`.** Defensivo; la spec no lo define. Con `p=nil` no se emite D010 ni gates.
2. **D010 con path vacío.** `os.Stat(root)` succeede y no se emite D010. El parser no produce `Asset.Path` vacío; es ambigüedad de modelos manuales.
3. **D010 con path `"."`.** Es el root y existe; no D010. Coincide con “directorio existente NO da D010”.
4. **D010 con escape interno (`a/../../x`).** Solo se rechaza `..` exacto o prefijo `../`; un path manual con `a/../../escape` puede existir fuera del root y no dar D010. El parser normaliza a `../escape`.
5. **D010 con symlink a un archivo fuera del root.** `os.Stat` succeede; no D010. La regla es existencia, no contención.
6. **D010 con symlink roto.** `os.Stat` falla → D010.
7. **D010 con permisos.** Un archivo `000` sigue existiendo para `Stat`; no D010. La regla es existencia, no legibilidad.
8. **D010 con backslashes y rutas Windows.** En Linux `sub\x.txt` y `C:\x.txt` no son absolutos para `path.IsAbs`; al no existir dan D010, pero si existiera un archivo literal con ese nombre podrían no darlo. El parser usa `/`.
9. **D013 con keys de menos de 3 segmentos.** `Contains` usa nombres vacíos (`subdominio ""`, `concepto ""`, `dominio ""`). Sondas: `A` → `[D013 D104]`; `""` → `[D013 D104]`.
10. **D013 con key de exactamente 3 segmentos.** `Contains` la acepta; sin diagnósticos si el concepto existe. El parser descartaría esa key por D002, pero `Validate` no valida gramática.
11. **D104 con keys de menos de 3 segmentos.** Se ignoran para marcar conceptos usados (decisión fijada). Sonda: `A`, `A.B` → `[D013 D013 D104]`.
12. **Orden de D104.** El código recorre dominio → subdominio → concepto con `sort.Strings` por nivel. Sonda con conceptos `A.B.C` y `A-.B.C`: orden real `A.B.C` y luego `A-.B.C`; un orden lexicográfico por ID completo daría `A-.B.C` primero. La spec solo pide “recorrido ordenado”.
13. **Orden de D010.** Sigue el orden del slice `Assets` (Aggregate ya lo ordena); no se reordena en `Validate`.
14. **D011-B File/Line.** Decisión fija: `File="dicc.toml"`, `Line=0`; la spec no lo fija.
15. **Case sensitivity.** IDs y conceptos son case-sensitive; `a.b.c.X` no usa `A.B.C`.

## 4. Casos que pasaron (evidencia)

- **A D010:** root con `existe.txt` y `subdir/`; D010 solo en líneas 2,3,4,5,7; sin D010 en 1 ni 6; mensajes exactos.
- **B `t.Missing`:** keys fuera + asset faltante → solo D010.
- **C `t=nil`:** solo D010; sin panic.
- **D `t.Empty`:** 3 keys → un D011-B exacto (`3 claves`), sin D013/D104; 0 keys → 0 diagnósticos.
- **E D013:** 3 diagnósticos en orden `A.B.D.Y`, `A.Q.C.Z`, `Z.B.C.W`, con detalles y orígenes exactos.
- **F D104:** `A.B.D` y `E.F.G`, en ese orden, Warning, `dicc.toml:0`.
- **G key fuera no usa concepto:** D013 `dominio "X"` + D104 `A.B.C`.
- **H interacción:** D010, D013, D104 en ese orden.
- **I taxonomía parcial:** `dicc.toml` con campo inválido + conceptos válidos; `Validate` emite D013/D104 normales, sin panic.
- **J determinismo:** mismas diagnósticos con mapas construidos en distinto orden.
- **K robustez:** `p=nil`, `Keys=nil`, `Assets=nil`, `&Taxonomy{}` → sin panic.
- **L invariantes:** no se escribe en root; `ProjectModel` no se muta; `Fix==""`; solo D010/D011/D013/D104; severidades correctas.
- **Extras D010:** directorio existente sin D010; symlink roto → D010; symlink a existente sin D010; duplicados → dos D010; path vacío y `.` sin D010; root inexistente/archivo → D010; backslash y `C:\` → D010; escape interno sin D010; permisos `000` sin D010.
- **Extras gates:** D010 antes de D011-B; `Missing`/`nil` suprimen D013/D104; `Empty` con 0/1 keys; mensaje `1 claves`.
- **Extras D013:** >4 segmentos y válidas sin diagnóstico; <3 y vacía documentadas; case → D013; key de 3 segmentos sin diagnóstico.
- **Extras D104:** todas usadas; varias keys del mismo concepto; sin keys → D104 por concepto; <3 ignoradas; case; orden jerárquico documentado.

## 5. Tests dejados en la copia

- `/tmp/dicc-contratest-f6/internal/index/validate_contratest_test.go` — matriz A–M, extras, sondas y regresión del bug B1.
- Test que falla intencionadamente: `TestValCT_BugNilKey`.
