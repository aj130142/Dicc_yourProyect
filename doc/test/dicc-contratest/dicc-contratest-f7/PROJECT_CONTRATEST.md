# Contratest adversarial — dicc v5, fase 7 (proyección)

Copia de trabajo: `/tmp/dicc-contratest-f7` (repositorio original intacto salvo este informe).
Fecha: 2026-12-01.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f7 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f7
cd /tmp/dicc-contratest-f7
go build ./... && go vet ./... && go test ./...        # gate base: ok
go test ./internal/index -run 'TestProjCT' -v          # contratest
go test ./internal/index -run 'TestProjCT' -skip 'TestProjCT_BugD016PrimeraGenerada'
go test ./... -skip 'TestProjCT_BugD016PrimeraGenerada'
```

- Tests de contratest: **20** funciones en `internal/index/project_contratest_test.go`, **30** entradas `=== RUN` con subtests.
- Con bugs incluidos: **1 test falla** (`TestProjCT_BugD016PrimeraGenerada`).
- Excluyendo ese test: `ok dicc/internal/index`; gate completo con `-skip` verde.
- `go vet ./...`: limpio.
- No se modificó producción; solo se agregó `project_contratest_test.go` en la copia.
- **1 bug confirmado (medio):** D016 cita la ruta lexicográficamente primera en lugar de la primera generada.

## 2. Hallazgos por severidad

### Medio

#### M1. D016 invierte la “primera” ruta cuando la primera generada no es la lexicográficamente menor

- Spec: §7.1 (colisiones de rutas) + §7.5; decisión fijada: “uno por ruta posterior dentro de un grupo case-insensitive, citando la primera. Duplicados exactos se detectan con la lista de intentos (el mapa solo guarda el primero).”
- Causa: `colisiones` hace `sort.Strings(ordenados)` sobre `intentos` antes de elegir la primera por fold. El orden de generación (conceptos ordenados, keys ordenadas, seg4 ordenados) sí es determinista, pero el sort lo reordena por ruta.
- Fixture mínimo:
```go
tax := taxCon("DOM.SUB.AAA", "DOM.SUB.BBB")
modConcept(tax, "DOM", "SUB", "AAA", func(c *Concepto) { c.Archivo = "x" })
modConcept(tax, "DOM", "SUB", "BBB", func(c *Concepto) { c.Archivo = "X" })
// keys DOM.SUB.AAA.A y DOM.SUB.BBB.B
```
- Orden de generación: `dicc/DOM/SUB/x.md` (AAA) y después `dicc/DOM/SUB/X.md` (BBB).
- Esperado: un D016 en `dicc/DOM/SUB/X.md` con
  `ruta "dicc/DOM/SUB/X.md" colisiona con "dicc/DOM/SUB/x.md"`; el mapa conserva `x.md` con el contenido de AAA.
- Real: D016 en `dicc/DOM/SUB/x.md` con
  `ruta "dicc/DOM/SUB/x.md" colisiona con "dicc/DOM/SUB/X.md"`. Es decir, reporta como colisionada la ruta que se generó primero y cita la segunda; el mapa sí conserva el primer contenido, por lo que el diagnóstico queda inconsistente.
- Repro: `go test ./internal/index -run TestProjCT_BugD016PrimeraGenerada -v`
- Fix sugerido (sin aplicar): recorrer `intentos` en orden de generación (sin `sort.Strings`) y registrar la primera ruta por fold; o registrar la primera en `add`. No cambia el contenido del mapa ni el resto de §7.3.

## 3. Ambigüedades de la spec (no bugs confirmados)

1. **Duplicado exacto de ruta:** el mapa guarda el primer contenido y el D016 cita la misma ruta (`ruta "X.md" colisiona con "X.md"`). Coincide con la decisión fijada; se documenta.
2. **Project con `p=nil` o `t=nil`:** devuelve mapa vacío no nil y 0 diagnósticos; defensivo, no definido por la spec.
3. **Keys manuales con <4 segmentos:** las de 2 segmentos quedan fuera por `Contains`; las de 3 pueden agruparse y no se parten (D111 si exceden). El parser las descartaría por D002.
4. **D112 en runas vs bytes:** el código mide runas (`utf8.RuneCountInString`); verificado con `é` (200 runas no D012, 201 runas D112).
5. **Conteo de líneas:** depende de la convención de EOF fijada (`...\n\n---\n`); verificado el borde exacto y `count-1`.
6. **FindOrphans ignora errores de I/O:** la firma no devuelve error; se documenta.
7. **`.md` case-sensitive y symlinks `.md` como archivo:** `.MD` ignorado; symlink `.md` huérfano reportado.
8. **`dicc` symlink a directorio:** `os.Stat` lo ve directorio, `WalkDir` no sigue el symlink raíz → resultado vacío. Coincide con “no seguir symlinks de directorio”; se documenta.
9. **D016 Unicode:** comparación con `strings.ToLower`, no `EqualFold`.
10. **`Key.Assets` en render vs `p.Assets`:** Project usa `Key.Assets`; `p.Assets` es para D010.
11. **Archivo igual al concepto:** D109 pertenece a taxonomía; Project no lo emite.
12. **`p.Vars` desordenado:** Project conserva el orden heredado; con `p.Vars` desordenado la tabla sale en ese orden (el invariante de `ProjectModel.Vars` es que Aggregate ya lo deja ordenado por `(File,Line,Name)`).

## 4. Casos que pasaron (evidencia)

- **A Render completo:** ruta `dicc/DOM/SUB/custom.md`, 0 diagnósticos, contenido byte a byte con Estado/Fase/Notas/Deps/Assets/Origen, tabla de variables, `|` escapado, separadores y EOF exactos.
- **B Fallback:** título `DOM.SUB.CON`, ruta `dicc/DOM/SUB/CON.md`, `- **Origen:** a.go`, EOF con un solo `\n`.
- **C Vacío:** `t=nil`, `t.Missing`, `t.Empty` → mapa vacío no nil, 0 diagnósticos.
- **D Fuera de taxonomía:** sin archivos ni D013.
- **E Vars:** tabla en orden heredado (v2 línea 3, v1 línea 11), var de otra key excluida, `|` escapado.
- **F Partición 51:** 3 archivos `S00/S01/S02`, sin `CON.md`, títulos `# DOM.SUB.CON  — S00`, 17 fichas por parte.
- **G Bordes fichas:** `max_fichas=2`; 2 keys → 1 archivo; 3 keys → 3 archivos.
- **H Líneas:** `max_lineas=1` → 2 archivos; `100000` → 1; borde exacto y `count-1` respetan `strings.Count(...,"\n")`.
- **I D111:** 51 con una de 4 segmentos → un D111 exacto y archivo único.
- **J Una pasada:** `max_fichas=1`, 6 keys con seg4 S00/S01 → 2 archivos, sin D111 ni subpartición.
- **K D016 base/cluster/duplicado exacto:** ONE X / TWO x → D016 `x.md` cita `X.md`; cluster `X,X,x` → dos D016; duplicado exacto → mapa con primer contenido y D016 citando la misma ruta.
- **L D112:** ruta 200 sin D112; 201 y 202 con D112 exacto; 200 runas con `é` sin D112 y 201 runas con D112; duplicado exacto largo → un solo D112.
- **M FindOrphans:** dos D103 en orden (`dicc/huerfano.md`, `dicc/sub/huerfano2.md`), `.txt` ignorado.
- **N Determinismo/robustez:** dos corridas y mapas construidos en distinto orden idénticos; `p/t` nil, `Keys` nil, key nil, `Vars` nil → sin panic.
- **Extras:** render opcional completo; vars desordenadas (documentado); FindOrphans sin `dicc`, `dicc` archivo, `.MD`, symlink `.md`, symlink de directorio, `dicc` symlink a directorio (vacío), `generated=nil`.

## 5. Tests dejados en la copia

- `/tmp/dicc-contratest-f7/internal/index/project_contratest_test.go` — matriz A–N, extras, sondas y regresión del bug M1.
- Test que falla intencionadamente: `TestProjCT_BugD016PrimeraGenerada`.
