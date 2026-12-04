# Informe General Test — Suites A y B

Fecha: 2026-12-03
Proyecto: `dicc` (CLI en Go 1.22, módulo `dicc`)
Alcance: auditoría de tests existentes (FASE 0), Suite A determinista
(FASE 1a), Suite B de límites (FASE 1b) y verificación completa.

## 1. Contexto y decisiones

`dicc` extrae un diccionario de términos desde directivas `//dicc:*` en código
Go, lo valida contra la taxonomía de `dicc.toml`, genera markdown en `dicc/` y
responde consultas (`ls`, `find`, `get`, `path`, `keys`, `status`).

Decisiones cerradas para esta ejecución:

| Decisión | Valores |
|---|---|
| Relación con tests existentes | Auditar y extender (sin borrar ni duplicar) |
| Dependencias nuevas | Ninguna: property-based con `math/rand` + fuzzing nativo |
| Cobertura objetivo | ≥90% en `internal/index` e `internal/cli` |
| Soak (CLI) | Ejecuciones repetidas de `check`+`index` sobre proyecto sintético |

## 2. FASE 0 — Auditoría

### 2.1 Estado inicial

- ~18 archivos `_test.go` existentes (parser, scan, diagnostics, taxonomy,
  validate, cache, aggregate, pipeline, project, query, check, keys, status,
  cli, regresión).
- `go test ./... -count=1`: todo en verde.
- Cobertura inicial: **89.5%** total.
- Diagnósticos D001–D018 y D101–D112: todos con al menos un assert.
- Fixtures por diagnóstico en `testdata/errores/DXXX`; fixtures funcionales en
  `testdata/ok`, `testdata/query`, `testdata/cache`.

### 2.2 Huecos encontrados

| Área | Hueco |
|---|---|
| Salidas complejas | Solo existía golden de `index` (`testdata/ok/expected`); sin goldens de `check`, `status`, `ls`, `find`, `get`, `path`, `keys` |
| Ramas unitarias | `FormatKeysJSON` 0% in-process (solo vía subproceso), `exprName` 0%, `recvTypeName` 50%, `fieldName` 66.7% |
| Caminos de error CLI | ramas de error de `runLs/runFind/runGet/runPath/runKeys/runIndex/runCheck/runStatus` sin cubrir |
| Suite B | inexistente: sin fronteras exactas, entradas hostiles, volumen, concurrencia, fallos inyectados, PBT/fuzz, benchmarks ni soak |

## 3. FASE 1a — Suite A (determinista)

Corre con la suite normal, sin tags. Requisitos: mismo input ⇒ mismo output,
sin red, sin reloj real, sin CWD implícito (todo en `t.TempDir()`), semillas
fijas, ejecutable en cualquier orden y con `-race`.

### 3.1 Archivos creados

| Archivo | Qué fija |
|---|---|
| `internal/cli/golden_test.go` | Goldens byte a byte de 16 salidas (exit + stdout + stderr); flag `-update` para regenerar; cada caso reconstruye su fixture |
| `testdata/golden/cli/*.golden` | `index`, `check`, `check-error`, `status`, `status-json`, `ls`, `ls-json`, `ls-toon`, `find`, `get`, `get-json`, `path`, `keys`, `keys-json`, `keys-tree`, `usage-error` |
| `internal/index/query_gap_test.go` | `FormatFind` JSON/TOON/vacío, formatos desconocidos, `FormatKeysJSON` directo, `Contains` en fronteras de nivel, `positiveInt` |
| `internal/index/parser_gap_test.go` | Receptores parentizados/genéricos/selector, campos embebidos, D006 sin símbolo |
| `internal/cli/error_paths_test.go` | Exit 2 controlado en todas las capas ante root/formato inválidos; helpers con nil y `dicc/` archivo |

Regeneración de goldens:

```bash
go test ./internal/cli -run TestGoldenCLI -update
```

### 3.2 Invariantes cubiertas por la Suite A

1. `index` con cache y sin cache produce `dicc/` idéntico byte a byte.
2. Los comandos de consulta nunca escriben `dicc/` ni `dicc.toml`.
3. Un diagnóstico por línea (escapes de `\`, tab, newline y CR; CRLF → `\r\n`).
4. Exit codes 0/1/2 según contrato.
5. Key inválida descarta su grupo sin panic.
6. JSON válido en todo `--json`; lista vacía es `[]`.
7. Segmentos de key se copian literalmente: sin path traversal.
8. `keys --tree`: hermanos alfabéticos, dos espacios por nivel.
9. Cache ilegible ⇒ D110 y reconstrucción, no fallo del comando.

## 4. FASE 1b — Suite B (límites)

Todos los archivos llevan `//go:build limits`, de modo que la corrida diaria
(`go test ./...`) sigue siendo rápida. Todas las entradas se generan en
`t.TempDir()`; nada toca el repositorio real.

| Archivo | Categoría | Casos |
|---|---|---|
| `internal/index/limits_boundary_test.go` | Fronteras | 4/3 segmentos (incluida inicial minúscula válida), 63/64/65 chars, reservados Windows case-insensitive (`con`, `Aux`, `COM9`, `lpt1`), desc 9/10 runas y 9/10 emojis, rutas 199/200/201 runas (D112), extremos portables de `positiveInt`, `max_fichas`/`max_lineas` 0/1/negativo/float/string, D112 de punta a punta |
| `internal/index/limits_hostile_test.go` | Entradas hostiles | TOML binario/truncado/4º nivel/campos desconocidos/tipos incorrectos/desc duplicada/tabla reservada; Go no parseable (D018); keys inyectadas; assets `../../etc/passwd` y `/etc/passwd` (D010); auto-dependencia (D106); CRLF mixto; Unicode/emoji/RTL/control chars |
| `internal/index/limits_volume_test.go` | Volumen | 200 archivos × 10 claves (2000 claves), desc de 1 MiB, 2000 notas, find sobre 1000 claves, determinismo del generado |
| `internal/index/limits_property_test.go` | PBT + fuzz | Semilla fija `0xD1CC5EED` y `parserSeed = propSeed ^ 0xBAD` impresas al fallar: gramática de key, mutaciones inválidas (inserción, borrado, punto duplicado y reservado), parser sin panic con bytes aleatorios, Aggregate determinista. Fuzz targets: `FuzzValidateKeyID`, `FuzzSplitVarArgs`, `FuzzSplitEmbedPatterns`, `FuzzParseFile` |
| `internal/index/limits_bench_test.go` | Benchmarks | `BenchmarkCheck`, `BenchmarkFind`, `BenchmarkAggregate`; presupuesto configurable con `DICC_BENCH_BUDGET_MS` (default 3000 ms) y fallo si se excede |
| `internal/cli/limits_faults_test.go` | Fallos inyectados | Build `limits && !windows`: raíz 0555 (index/init → exit 2), `dicc.toml` 000 → exit 2, cache 000/archivo/corrupta → D110 y reconstrucción, consulta con cache no escribible → silencio, `dicc/` como archivo → exit 2 sin tocarlo, tmp huérfano tras escritura interrumpida, destino no escribible en `writeGenerated`, `status` con `dicc/` ilegible → exit 2 |
| `internal/cli/limits_concurrency_test.go` | Concurrencia | 8 goroutines mezclando `index` y `ls --json` sobre misma raíz/cache; JSON válido, 4 entradas de cache, árbol `dicc/` completo y sin temporales |
| `cmd/dicc/limits_concurrency_test.go` | Concurrencia real | 6 procesos `dicc index` simultáneos; stdout/stderr, cache, árbol `dicc/` contra una corrida de referencia y temporales; el binario hijo no se compila con `-race` |
| `internal/cli/limits_soak_test.go` | Resistencia | `-soak.iters` (default 10) de `check`+`index`, más mutaciones agregar/modificar/eliminar; `dicc/` idéntico, cache válido, sin fuga de FDs y sin `.dicc-tmp-*` ni `model-*.tmp` |

Los tests que dependen de permisos POSIX se omiten automáticamente si se corre
como root (`os.Geteuid() == 0`).

## 5. Verificación

Entorno: linux/amd64, Go 1.22+.

| Comprobación | Resultado |
|---|---|
| `gofmt -l internal cmd` | sin salida |
| `go vet ./...` y `go vet -tags limits ./...` | OK |
| `GOOS=linux GOARCH=386 go vet -tags limits ./...` | OK (antes fallaba por overflow) |
| `go build ./...` | OK |
| Suite A: `go test ./... -count=1 -race` | OK (3 paquetes) |
| Suite B: `go test -tags limits ./... -count=1 -race -timeout 30m` | OK (3 paquetes; el binario hijo de concurrencia no lleva `-race`) |
| Fuzz (4 targets, 5 s c/u) | 0 fallos; los conteos dependen del entorno y no se re-ejecutaron en la revisión |
| Benchmarks | Check 17.0 ms/op · Find 1.14 ms/op · Aggregate 4.31 ms/op (presupuesto 3000 ms) |
| Soak 20 iteraciones + mutaciones | OK |
| Cobertura `internal/cli` | **92.9%** |
| Cobertura `internal/index` | **92.9%** |

## 6. Comandos de ejecución

```bash
# Suite A — rápida y determinista (corrida diaria)
go test ./... -count=1
go test ./... -count=1 -race

# Suite B — lenta/extrema
go test -tags limits ./... -count=1 -timeout 30m
go test -tags limits ./... -count=1 -race -timeout 30m

# Portabilidad del build etiquetado
GOOS=linux GOARCH=386 go vet -tags limits ./...

# Fuzzing (reproducible; go imprime el corpus al fallar)
go test -tags limits -run '^$' -fuzz '^FuzzValidateKeyID$' -fuzztime 30s ./internal/index
go test -tags limits -run '^$' -fuzz '^FuzzSplitVarArgs$' -fuzztime 30s ./internal/index
go test -tags limits -run '^$' -fuzz '^FuzzSplitEmbedPatterns$' -fuzztime 30s ./internal/index
go test -tags limits -run '^$' -fuzz '^FuzzParseFile$' -fuzztime 30s ./internal/index

# Benchmarks con presupuesto
go test -tags limits -run '^$' -bench . -benchmem ./internal/index
DICC_BENCH_BUDGET_MS=5000 go test -tags limits -run '^$' -bench . ./internal/index

# Soak configurable (el flag del binario va DESPUÉS del paquete)
go test -tags limits -run '^TestSoak$' -timeout 2h ./internal/cli -soak.iters=50

# Cobertura total (incluye Suite B)
go test -tags limits -cover ./...
```

## 7. Riesgos NO cubiertos

| Riesgo | Motivo / qué haría falta |
|---|---|
| Fugas de memoria | El assert de heap se omitió por flakiness; haría falta perfilado con `runtime/pprof` en un entorno estable |
| Disco lleno real (`ENOSPC`) | No hay forma portable de simularlo; requiere loop device o tmpfs acotado |
| Cancelación real con SIGKILL a mitad de escritura | Se simuló con un temporal huérfano; un kill real exigiría sincronización por señales |
| Semántica de filesystem de Windows | `limits_faults_test.go` queda excluido con `limits && !windows`; los tests de permisos POSIX no aplican en Windows |
| NFS / múltiples máquinas | La concurrencia probada es misma máquina; locks y coherencia entre hosts quedan fuera |
| Timing real de disco | Los benchmarks miden la máquina de ejecución; sin presupuesto absoluto en CI |

## 8. FASE 2 — Resultados de la verificación final

Fecha de ejecución: 2026-12-03. Plan: `doc/test/GeneralTest/FASE2_PLAN.md`.

### 8.1 Pasos 1–7

| # | Paso | Resultado |
|---|---|---|
| 1 | Higiene | `gofmt` sin salida; `go vet ./...`, `go vet -tags limits ./...` y `go build ./...` OK |
| 2 | Suite A (`-race`) | OK: cmd/dicc, internal/cli, internal/index |
| 3 | Suite B (`-race`, `-tags limits`) | OK: cmd/dicc, internal/cli, internal/index |
| 4 | Fuzz 4 × 30 s | 0 crashes. Ejecuciones: ValidateKeyID 4.326.396 · SplitVarArgs 3.844.385 · SplitEmbedPatterns 1.105.928 · ParseFile 109.279 |
| 5 | Soak 50 iteraciones | OK: `dicc/` idéntico byte a byte, cache válido, sin fugas de FDs |
| 6 | Benchmarks | Check 21,24 ms/op · Find 1,16 ms/op · Aggregate 3,93 ms/op (presupuesto 3000 ms) |
| 7 | Cobertura | `internal/cli` 92,9% · `internal/index` 92,9% (≥90%) |

### 8.2 Paso 8 — Mutaciones (spot-check)

Cada mutación se aplicó temporalmente, se verificó RED y se revirtió con
`git checkout`. Al cierre: 0 cambios en archivos rastreados.

| ID | Mutación | Tests que la cazaron | Veredicto |
|---|---|---|---|
| M1 | `minSegmentos = 4` → `3` en `internal/index/parser.go` | `TestLimitsKeyIDFronteras`, `TestLimitsPropertyKeyGrammar`, `TestParserDiagnosticoUnico`, `TestErrores` | RED ✓ |
| M2 | quitar escape de `"` en `quotedEscaper` (`internal/index/query.go`) | `TestFormatLSPlain`, `TestFormatTOON` (index) y `TestLsPlain`, `TestLsTOON` (cli) | RED ✓ |
| M3 | `Cache.Lookup` devuelve `fm, true` incondicionalmente (`internal/index/cache.go`) | `TestLookup`, `TestLookupSavedAtInvalidos`, `TestCacheInvalidaContenido` | RED ✓ |

### 8.3 Criterios de aceptación

| Criterio | Estado |
|---|---|
| Todos los comandos de §2 en verde | ✓ |
| Cobertura ≥90% en ambos paquetes | ✓ (92,9% / 92,9%) |
| Fuzz sin crashes en las 4 campañas | ✓ |
| Las 3 mutaciones detectadas | ✓ |
| Código de producción sin cambios al cierre | ✓ |
| Riesgos no cubiertos documentados | ✓ (§7, sin cambios) |
| Markdown generado con `Origin.File` hostil | `internal/index/project.go` escribe el path crudo en `- **Origen:**`; un filename con newline agrega una línea al `.md` (fuera del contrato 11.1) |
| `-update` con goldens obsoletos | Regenera los casos existentes, pero no borra `.golden` que ya no tienen caso; la detección queda manual |

## 8. Revisión de la suite (2026-12-03)

Correcciones aplicadas tras auditar el informe y los tests:

- `limits_boundary_test.go`: elimina el overflow de `int(math.MaxInt64)`; ahora compila en 32 bits y
  cubre `max_lineas` negativo/float/string, inicial minúscula y D112 de punta a punta.
- `limits_property_test.go`: imprime `parserSeed` correcto, mutaciones más variadas, generador con
  inicial minúscula y `FuzzSplitVarArgs` sin rama muerta.
- `limits_hostile_test.go`: valida la línea de D018 y los dos D105 esperados.
- `limits_volume_test.go`: exige cero diagnósticos y comparación completa determinista.
- `parser_gap_test.go`: agrega una key sobre un campo embebido y valida su símbolo.
- `golden_test.go`: cada golden reconstruye su fixture; `status` ejecuta su propio `index`; se
  agregan `check-error` (exit 1) y `usage-error` (exit 2); `--root=` compara salida completa.
- `error_paths_test.go`: ahora verifica stdout vacío y stderr no vacío.
- `limits_faults_test.go`: excluido en Windows y agrega consulta con cache no escribible.
- Concurrencia: el caso in-process compara cache y árbol `dicc/`; el de procesos compara contra una
  corrida de referencia, valida stdout/stderr y busca temporales.
- Soak: agrega/muta/elimina archivos, escanea `.dicc-cache/model-*.tmp` y endurece el gate de FDs.
- Gate verificado: Suite A/B con `-race`, vet normal y con tags, y vet `GOARCH=386` con tags.

Quedan como limitaciones: el markdown con `Origin.File` crudo, la no purga automática de goldens
obsoletos y los conteos de fuzz dependientes del entorno.
