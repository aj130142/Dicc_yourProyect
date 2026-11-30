# Contratest adversarial — dicc v5, fase 4 (taxonomía)

Copia de trabajo: `/tmp/dicc-contratest-f4` (repositorio original intacto).
Fecha: 2026-11-30.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f4 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f4
cd /tmp/dicc-contratest-f4
go build ./... && go vet ./... && go test ./...        # gate base: ok
go test ./internal/index -run 'TestTaxContratest' -v   # contratest
go test ./internal/index -run 'TestTaxContratest' -skip 'TestTaxContratestBug|TestTaxContratestG_Archivo/largo'
go test ./... -skip 'TestTaxContratestBug|TestTaxContratestG_Archivo/largo'
```

- Tests de contratest: **22** funciones en `internal/index/taxonomy_contratest_test.go`, **92** entradas `=== RUN` con subtests.
- Con bugs incluidos: **3 tests top-level fallan** (`TestTaxContratestBugNombresSinMaximo`, `TestTaxContratestBugArchivo65`, `TestTaxContratestG_Archivo` por su subtest `largo`), **5 subtests fallan**.
- Excluyendo esos tests de regresión: `ok dicc/internal/index`; gate completo con `-skip` verde.
- `go vet ./...`: limpio.
- No se modificó producción; solo se agregó `taxonomy_contratest_test.go`.
- **1 bug confirmado** (raíz única, 4 superficies): nombres de tabla y `archivo` de más de 64 caracteres se aceptan sin D012.

## 2. Hallazgos por severidad

### Alto

#### A1. Los nombres de tabla y `archivo` no validan el máximo de 64 caracteres

- Spec: §4.1 + §3.1 — los nombres de tabla cumplen la regla de segmento §3.1 (máximo 64) y el valor de `archivo` también.
- Causa: `validTableName` y la validación de `archivo` usan `validSegment`, que chequea charset/primer carácter/reservados pero **no la longitud**. El máximo solo se aplica en `validateKeyID` del parser, que la taxonomía no invoca.
- Fixture mínimo (dominio):
```toml
[aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa]   # 65 a
desc = "a"
```
- Esperado: exactamente un `D012`; dominio omitido; `Empty()==true`.
- Real: **0 diagnósticos**; dominio conservado:
  `Dominios:map[aaaa…a:{Desc:a Subdominios:map[]}]`, `Empty()==false`.
- Fixture subdominio:
```toml
[A]
desc = "a"
[A.aaaa…a]            # 65 a
desc = "b"
[A.aaaa…a.concepto]
desc = "c"
```
- Esperado: 1 `D012`; subdominio omitido; `Empty()==true`.
- Real: 0 diagnósticos; subdominio y concepto conservados.
- Fixture concepto:
```toml
[A]
desc = "a"
[A.B]
desc = "b"
[A.B.aaaa…a]          # 65 a
desc = "c"
```
- Esperado: 1 `D012`; concepto omitido; `Empty()==true`.
- Real: 0 diagnósticos; concepto conservado.
- Fixture `archivo`:
```toml
[A]
desc = "a"
[A.B]
desc = "b"
[A.B.C]
desc = "c"
archivo = "aaaa…a"    # 65 a
```
- Esperado: 1 `D012`; concepto conservado; `Archivo==""`.
- Real: 0 diagnósticos; `Archivo=="aaaa…a"` guardado.
- Controles que sí pasan: nombre de tabla de **64** caracteres y `archivo` de **64** caracteres se aceptan sin diagnóstico.
- Repro:
```
go test ./internal/index -run TestTaxContratestBugNombresSinMaximo -v
go test ./internal/index -run TestTaxContratestBugArchivo65 -v
go test ./internal/index -run 'TestTaxContratestG_Archivo/largo' -v
```
- Fix sugerido (sin aplicar): en taxonomía, validar `utf8.RuneCountInString(s) > 64` además de `validSegment` para nombres de tabla y para `archivo` (o compartir un helper que aplique la regla completa de §3.1).

## 3. Ambigüedades de la spec (no bugs confirmados)

1. **`desc = "   "`** no produce D108: el código solo considera vacío el string `""`. §4.1 dice “sin desc o con desc vacía”; no define si whitespace cuenta como vacío. Comportamiento real: sin D108.
2. **Nombres de campo prohibidos con mayúsculas**: `[A.DESC]` se acepta como subdominio. La spec prohíbe `desc`, `archivo`, `max_fichas`, `max_lineas` sin aclarar case folding; solo los reservados Windows se explicitan como case-insensitive. Comportamiento real: `DESC` válido, `desc` inválido.
3. **Cuarto nivel sin concepto explícito**: `[A.B.C.D]` implícito crea `C` sin `desc`; el parser emite `D012` + `D108` y conserva `C`. No está claro si `C` implícito debe considerarse concepto o descartarse con el subárbol.
4. **Root inexistente**: `LoadTaxonomy("/no/existe")` devuelve D011-A (`Missing=true`), no un error de I/O. El prompt O lo pide documentar; es consistente con “no existe el archivo”, pero conviene fijarlo como decisión.
5. **`dicc.toml` symlink roto**: se trata como ausencia (D011-A), no como error de I/O.
6. **`Contains` con menos de 3 segmentos**: el detalle usa nombre vacío (`subdominio ""`, `concepto ""`, `dominio ""`). Decisión fijada lo marca como ambigüedad; se verificó el comportamiento real.
7. **Orden D108/D109 dentro de un concepto**: con `desc=""` y `archivo="C"`, el orden real es `D109` y luego `D108` (determinista por claves ordenadas). La spec no fija ese orden; `SortDiagnostics` lo resolvería por código.
8. **Cascadas D012 + D108/D109**: un concepto conservado con D012 también recibe D108 si falta `desc`, y D109 si `archivo` es redundante. Coincide con la decisión de taxonomía parcial; se documenta el comportamiento real.

## 4. Casos que pasaron (evidencia)

- **A válida**: 0 diagnósticos, `Missing=false`, `Empty=false`, campos y `Contains` exactos.
- **B sin archivo**: taxonomía no nula, `Missing=true`, `Empty=true`, exactamente 1 D011-A con `File="dicc.toml"`, `Line=0`, mensaje exacto y error Go nil.
- **C vacío/comentarios/esqueleto**: 0 diagnósticos, `Missing=false`, `Empty=true`.
- **D cuarto nivel**: 1 D012, `A.B.C` conservado, `Empty=false`.
- **E unknown parcial**: 1 D012 por `foo`; A/B/C conservados; `Contains("A.B.C.X")=true`.
- **F desc**: ausente y vacío → D108 exacto y concepto conservado; `desc=1` → solo D012 (sin D108); whitespace → sin D108 (ambigüedad).
- **G archivo**: `"C"` → D109 exacto y `Archivo=="C"`; `"otro"` → 0; `"x.y"`, `""`, `"CON"` → D012 y `Archivo==""`; `archivo=1` → D012; 64 control válido; 65 → bug A1.
- **H max**: 0, -1, 1.5, `"3"`, true, array, tabla → D012 y valor 0; 1 → sin diagnóstico; `9223372036854775807` aceptado en 64-bit.
- **I raíz**: `foo=1` → D012 y taxonomía vacía; `[[A]]` → D012 sin panic; escalar + dominio válido conserva el dominio.
- **J nombres**: `[1A]`, `[A.1B]`, `[A.B.1C]`, `[con]`, `[A.COM1]`, `[A.B.LPT9]`, `[A.archivo]`, `[A.B.max_fichas]`, `[desc]`, `["A.B"]`, `["ÑA"]`, `[""]` → D012; `com10`, `COM0`, `LPT10`, `A-B_C` y 64 chars → válidos.
- **K Empty**: vacío/comentarios/solo dominios/dominio+subdominio/nombre inválido → true; concepto (con o sin desc) → false.
- **L Contains**: éxito con 3 y con extra; detalles `dominio/subdominio/concepto "X"`; primer nivel faltante; <3 segmentos con detalle vacío; case-sensitive; sin validación de gramática en segmentos extra; `Missing` y taxonomía cero.
- **M determinismo**: 2 D012 y dos cargas con `reflect.DeepEqual` idéntico.
- **N TOML**: `[A` → 1 D012; tabla/campo duplicado → D012; dotted keys, inline table, inline anidado, BOM+CRLF, UTF-8 inválido, tablas implícitas y padre explícito después → comportamiento esperado; array de tablas en nivel 2 → D012.
- **O I/O**: `dicc.toml` directorio → error Go (sin D012/D011); root archivo → error; root inexistente → D011-A; sin permisos → error; symlink roto → D011-A.
- **P invariantes**: `File="dicc.toml"`, `Line=0`, `Fix=""`; severidades correctas; `LoadTaxonomy` no escribe en el directorio.

## 5. Tests dejados en la copia

- `/tmp/dicc-contratest-f4/internal/index/taxonomy_contratest_test.go` — matriz A–P, cobertura adicional, sondas de ambigüedad y regresiones del bug A1.
- Tests que fallan intencionadamente: `TestTaxContratestBugNombresSinMaximo` (subtests `dominio-65`, `subdominio-65`, `concepto-65`), `TestTaxContratestBugArchivo65` y `TestTaxContratestG_Archivo/largo`.
