# Contratest adversarial — dicc v5, fase 11 (consultas ls/find/get/path)

Copia de trabajo: `/tmp/dicc-contratest-f11` (repositorio original intacto salvo este informe).
Fecha: 2026-12-03. Entorno: Linux amd64, Go 1.27.4, uid 1000, umask 022.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f11 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f11
cd /tmp/dicc-contratest-f11
gofmt -l internal cmd
go build ./...
go vet ./...
go test ./... -count=1
go test ./... -count=2
go test ./internal/cli -run 'TestQueryCT' -count=1 -v
```

- Tests de contratest: **23** funciones `TestQueryCT...` en `internal/cli/query_contratest_test.go`, **55** entradas `=== RUN` con subtests.
- Resultado: **23 pass, 0 fail, 0 skip**. `go test ./... -count=1` y `-count=2` verdes; `gofmt -l internal cmd` sin salida; `go build` y `go vet` verdes.
- **No se confirmó ningún bug** en `ls`, `find`, `get`, `path`, los formatos plain/JSON/TOON, el aviso de diagnósticos ni la interacción con cache.
- No se modificó producción. En la copia solo se agregó `query_contratest_test.go`. En el original solo se agregó este informe.
- `testdata/` quedó idéntico: hash SHA-256 del listado antes y después `e18f1b88a1f46b98a512a300b39f59825db77e54cb550c8274613e6c1b14b7e6`.
- `diff -rq` original vs copia (excluyendo `.git`, `doc`) solo muestra `internal/cli/query_contratest_test.go`.

## 2. Hallazgos por severidad

**Ningún bug confirmado.** No quedó ningún test fallando intencionalmente.

### Riesgos/ambigüedades observadas (no bugs)

1. **Textos/keys que empiezan con `-`** se interpretan como flags; no existe `--`. Verificado: `find -x`, `get -x` y similares → exit 2.
2. **`--plain` repetido** es idempotente; mezclar formatos (`--json --plain`, `--toon --json`) → exit 2.
3. **`get ""` y `path ""`** tratan la key vacía como inexistente (exit 1); **`find ""`** es usage (exit 2) y no ejecuta `Load`.
4. **`get` con `Desc` vacía** omite la línea `Desc` (decisión/§10.1).
5. **Var con desc vacía** produce `  - nombre: ` con espacio final.
6. **TOON** quotea id/file/estado solo si hay caracteres fuera de `A-Za-z0-9_-./`; los no ASCII van quoted y con escapes. `find` usa `strings.ToLower`, no casefold completo.
7. **Consultas crean cache** aunque haya errores de parser; un proyecto vacío sin `.go` no crea `.dicc-cache/` (decisión de fase 10). `find ""` y los errores de flags/root no llegan a `Load`, por lo que no crean cache.
8. **Cache D110 warning** no dispara el aviso de stderr; los warnings solos (D102/D107/D110) tampoco.
9. **Root con `..`** se rechaza de forma estricta, incluso si normalizaría a un directorio válido; symlink final y variantes con barra/punto también se rechazan.
10. **`get --plain` no escapa la descripción**; `ls`/`find` sí escapan dentro de comillas.
11. **JSON usa `encoding/json`**, por lo que escapa `<`, `>`, `&` y controles según esa librería.
12. **`find hola mundo` sin comillas** son dos posicionales → exit 2; con comillas es un único texto y funciona.
13. **`get`/path con errores de Load** imprimen el aviso y después el resultado/mensaje; `ls`/`find` imprimen una sola línea de aviso.
14. **Root/interfaz histórica:** los informes de fases 8/9 decían que `check`/`index` no creaban cache; desde la fase 10 sí.
15. **`gofmt -l .`** falla por `testdata/errores/D018`; el gate válido es `gofmt -l internal cmd`.
16. **Save de cache falla en silencio**: root o `.dicc-cache` read-only no generan error en la consulta.
17. **TOON/plain no escapan newline** en nombres de archivo o estados; la spec solo exige escapar `\`, `"` y tab. No se probó con nombres de archivo con newline.

## 3. Casos verdes (evidencia A–N)

- **A. Flags:** válidos `ls --json/--toon/--plain`, `find x --json/--toon/--plain`, `get k --json/--plain`, `path k`, flags antes/después del posicional, repetidos idempotentes, `--root`/`--root=`, último `--root` gana. Inválidos: `get --toon`, `path --json/--plain/--toon`, conflictos de formato, `--tree`, `--no-cache` en consultas, `check/index/init --json`, `keys`, `status`, `--root R ls`, `Run(nil)`, `--`, `-x`, comando desconocido. Todos exit 2, stdout vacío, stderr no vacío, sin escrituras.
- **B. Posicionales:** `ls extra`, `find a b`, `get a b`, `path a b`, `find/get/path` sin argumento → exit 2. `find ""` → exit 2 y sin cache. `get ""`/`path ""` → exit 1 con `key "" no encontrada\n`.
- **C. `ls` plain:** salida exacta de `testdata/query/proyecto`: tres filas ordenadas, tabs, escapes de `"`/`\`/tab, estado vacío con tab final.
- **D. `find`:** match por ID y desc, case-insensitive, Unicode, texto con espacio positivo, texto con `"`/`\`/tab, flags después/antepuestos. Sin match: plain `""`, JSON `[]\n`, TOON header N=0.
- **E. TOON:** header `keys[N]{id,file,line,desc,estado}:`, filas de 2 espacios y exactamente 5 campos, `desc` siempre quoted, estado vacío con coma final, estado con espacio quoted, escapes y quoting de id/file/estado especiales/unicode, N=0 solo header.
- **F. JSON:** array para `ls`/`find`, `estado` omitido si vacío, campos en orden `id,file,line,desc,estado`, `[]\n` sin resultados, final `\n`. `get`: `id,desc,file,line` siempre; `estado,fase,simbolo,notas,deps,assets,vars` con omitempty; vars `{"name","desc"}`.
- **G. `get` plain:** orden exacto Key/Desc/Estado/Fase/Origen/Deps/Assets/Notas/Variables; omisiones; Origen siempre; símbolo entre paréntesis si existe; vars en orden; desc vacía omitida; var con desc vacía con espacio final; missing exacto.
- **H. `path`:** `src/main.go:13\n` para ALFA; missing con el mismo mensaje que `get`; key vacía exit 1.
- **I. Proyecto vacío:** `ls` plain vacío, JSON `[]\n`, TOON header N=0; `find` igual; `get`/`path` missing exit 1; sin `.dicc-cache/`.
- **J. Aviso:** key válida + key inválida D001 → exactamente `aviso: el código tiene diagnósticos; corré dicc check\n`, key válida en stdout, exit 0. Warnings solos (D102/D107) y D110 → stderr vacío. `get`/`path` missing con errores → aviso + mensaje, exit 1. D018 + key válida → un aviso y key visible. Cache corrupto + error de parser → un aviso y reconstrucción.
- **K. Semántica:** duplicados D007 solo ganadora; keys inválidas ausentes; keys fuera de taxonomía visibles sin `dicc.toml`; `dicc.toml` inválido ignorado; D008 muestra la key con desc vacía y `get` omite `Desc`; vars por key y orden.
- **L. Cache/read-only:** `ls`, `find`, `get`, `path` crean `.dicc-cache/model.json`; no crean `dicc/` ni tocan fuentes ni `dicc.toml`. Cache corrupto D110 sin aviso y reconstruido; cache read-only y root read-only siguen respondiendo sin error; `.dicc-cache` archivo y `model.json` directorio no rompen la consulta; `.go` sin keys crea cache; solo `dicc.toml` no crea cache.
- **M. Root/streams:** root inexistente/archivo/vacío, symlink final, chain, roto, `link/`, `link/.`, `link//`, `link/./`, `link/..`, `..`, `link/../link` → exit 2, stdout vacío, stderr no vacío y sin escrituras. Symlink intermedio + directorio real final funciona y cachea en el destino real. Rutas relativas válidas y rechazadas verificadas. Resultados en stdout; aviso/usage/errores en stderr.
- **N. Determinismo:** dos copias y dos corridas dan bytes idénticos; `SortedKeys`/`FindKeys`/`VarsForKey`/`Format*` con mapas en distinto orden son estables.

## 4. Tests dejados en la copia

- `/tmp/dicc-contratest-f11/internal/cli/query_contratest_test.go` — 23 funciones `TestQueryCT...`, 55 entradas con subtests, `package cli`.
- Cubre flags/dispatch, posicionales, `ls`/`find`/`get`/`path`, plain/JSON/TOON byte a byte, escapes y quoting, semántica de `Load`, avisos, cache/read-only, root/symlinks, determinismo y regresión.
- No hay tests fallando intencionalmente: no se confirmó ningún bug nuevo.
- No se modificó producción ni los tests existentes del repositorio original.

## 5. Addendum 11.1 (2026-12-03) — resolución del riesgo #17

El riesgo #17 se cerró con la **Fase 11.1**: los campos de archivo de `ls`, `find`, `get`
(Origen), `path`, `keys` (plain y `--tree`) y TOON escapan `\`→`\\`, tab→`\t`, newline→`\n` y
CR→`\r`; `desc` también escapa newline/CR; los diagnósticos escapan el path y los saltos de
línea del mensaje. JSON no cambia. Tests de regresión: `TestEscapePath`,
`TestFormatPathsEscapanControles`, `TestFormatTOONPathConNewline`,
`TestQueryPathsConNewline`, `TestQueryPathsConTabYBackslash`, `TestDiagnosticPathConNewline` y
`TestDiagnosticMensajeConPathNewline`. `issues.md` [11.1] queda resuelto.
