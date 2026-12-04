# Plan de ejecución — FASE 2 (verificación final y entrega)

Fecha: 2026-12-03
Proyecto: `dicc`
Prerrequisito: FASE 0 (auditoría), FASE 1a (Suite A) y FASE 1b (Suite B)
completadas y en verde. Estado verificado: gofmt limpio, vet/build OK,
Suite A y B OK con `-race`, cobertura 92.9% / 92.9%.

## 1. Objetivo

Puerta de calidad final: demostrar que las suites no solo pasan, sino que
cazan bugs reales (mentalidad de mutación), y dejar el registro reproducible
antes de cerrar el trabajo.

## 2. Pasos de ejecución

| # | Paso | Comando | Criterio de aprobación |
|---|---|---|---|
| 1 | Higiene | `gofmt -l internal cmd` · `go vet ./...` · `go vet -tags limits ./...` · `go build ./...` | salida vacía / sin errores |
| 2 | Suite A | `go test ./... -count=1 -race` | 3 paquetes ok |
| 3 | Suite B | `go test -tags limits ./... -count=1 -race -timeout 30m` | 3 paquetes ok |
| 4 | Fuzz extendido | 4 targets × 30 s (uno por corrida, ver comandos) | 0 crashes; registrar ejecuciones |
| 5 | Soak extendido | `go test -tags limits -run '^TestSoak$' -timeout 2h ./internal/cli -soak.iters=50` | `dicc/` idéntico, sin fugas de FDs |
| 6 | Benchmarks | `go test -tags limits -run '^$' -bench . -benchmem ./internal/index` | dentro del presupuesto (3000 ms default) |
| 7 | Cobertura | `go test -tags limits -cover ./...` | ≥90% en `internal/index` e `internal/cli` |
| 8 | Mutación (spot-check) | 3 mutaciones manuales, una por área (ver §3) | cada mutación produce RED en al menos un test |
| 9 | Registro y cierre | actualizar `INFORME.md` con sección FASE 2 + riesgos actualizados | — |

### Comandos de fuzz (paso 4)

```bash
go test -tags limits -run '^$' -fuzz '^FuzzValidateKeyID$'      -fuzztime 30s ./internal/index
go test -tags limits -run '^$' -fuzz '^FuzzSplitVarArgs$'       -fuzztime 30s ./internal/index
go test -tags limits -run '^$' -fuzz '^FuzzSplitEmbedPatterns$' -fuzztime 30s ./internal/index
go test -tags limits -run '^$' -fuzz '^FuzzParseFile$'          -fuzztime 30s ./internal/index
```

## 3. Mutaciones (paso 8)

Se aplican temporalmente, se corre la suite, se verifica RED y se revierten.
Nunca se commitean. Las mutaciones se aplican solo sobre archivos de
producción versionados y limpios.

| ID | Área | Mutación | Test que debe cazarla |
|---|---|---|---|
| M1 | parser | `minSegmentos = 4` → `3` en `internal/index/parser.go` | tests de D002 (`TestErrores`, `TestLimitsKeyIDFronteras`) |
| M2 | query | quitar el escape de `"` de `quotedEscaper` en `internal/index/query.go` | `TestFormatTOON`, goldens de `ls`/`find` en `internal/cli` |
| M3 | cache | en `Cache.Lookup`, devolver `fm, true` incondicionalmente | `TestCacheInvalidaContenido`, `TestCacheNoCache` |

Reversión: `git checkout -- <archivo>` tras cada mutación, verificando
`git status` limpio para producción.

## 4. Entregables

- Sección `FASE 2 — Resultados` agregada a `doc/test/GeneralTest/INFORME.md`
  con: salidas de cada paso, ejecuciones de fuzz, números de benchmarks,
  cobertura final y tabla de mutaciones con el test que las cazó.
- Tabla de riesgos no cubiertos actualizada (sin cambios salvo hallazgos).

## 5. Criterios de aceptación globales

1. Todos los comandos de §2 en verde.
2. Cobertura ≥90% en ambos paquetes.
3. Fuzz sin crashes en las 4 campañas.
4. Las 3 mutaciones detectadas (al menos un test falla por mutación).
5. Repositorio sin cambios en código de producción al cierre.
6. Riesgos no cubiertos documentados y vigentes.
