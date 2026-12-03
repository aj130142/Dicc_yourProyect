# Contratest adversarial — dicc v5, fase 15 (11.1 + regresión)

Copia de trabajo: `/tmp/dicc-contratest-15`.
Fecha: 2026-12-03. Entorno: Linux amd64, Go 1.27.4, uid 1000, umask 022.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-15 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-15
cd /tmp/dicc-contratest-15
gofmt -l internal cmd
go build ./...
go vet ./...
go test ./... -count=1
go test ./... -count=2
go test ./... -count=1 -skip 'TestCT15Bug'
go test ./... -count=2 -skip 'TestCT15Bug'
go test ./internal/index -run '^$' -fuzz FuzzEscapePath -fuzztime=2s
go test ./internal/index -run '^$' -fuzz FuzzTOONField -fuzztime=2s
```

- Tests nuevos:
  - `internal/index/ct15_escape_test.go`: 3 tests + 2 fuzz targets, 48 entradas `=== RUN` con semillas.
  - `internal/cli/ct15_escape_test.go`: 15 tests, 73 entradas `=== RUN`.
  - Total: **20 funciones** (18 tests + 2 fuzz), **121 entradas** en la corrida normal.
- Resultado: **19 pass, 1 fail intencional, 0 skip**.
- Con `-skip 'TestCT15Bug'`: suite completa verde (`-count=1` y `-count=2`).
- Gate base y final: `gofmt -l internal cmd`, `go build ./...`, `go vet ./...` limpios.
- `testdata/` sin cambios: hash SHA-256 antes/después `e18f1b88a1f46b98a512a300b39f59825db77e54cb550c8274613e6c1b14b7e6`.
- **1 bug confirmado:** el CRLF dentro del mensaje de un diagnóstico se colapsa a `\n`.

## 2. Gate base y final

- Base: `go test ./... -count=1` verde antes de agregar tests.
- Final con bug incluido: `go test ./... -count=1` falla solo `TestCT15BugDiagMensajeCRLFColapsado`.
- Final sin el test intencional: verde con `-count=1` y `-count=2`.
- `gofmt -l internal cmd`, `go build ./...` y `go vet ./...` verdes.

## 3. Hallazgos por severidad

### Medio — M1. CRLF en mensajes de diagnóstico se colapsa a LF

- **Spec/decisión:** `issues.md` [11.1] y README: el path escapa `\`→`\\`, tab→`\t`, newline→`\n`, CR→`\r`; los newline/CR que aparezcan dentro del mensaje también se escapan. §11.1 fija el contrato de “una línea por diagnóstico”.
- **Fixture mínimo:** dos `.go` con la misma key; el ganador se llama `a\r\nb.go` y el duplicado `z.go`. `check --no-cache` e `index --no-cache`.
- **Esperado:** el mensaje D007 contiene el path ganador con CR y LF preservados como escapes: `src/a\r\nb.go:<linea>`.
- **Real:**
  ```
  src/z.go:5: error D007: key "DOM.SUB.CORE.ALFA" duplicada (ya declarada en src/a\nb.go:5)
  ```
  El CRLF quedó como un solo `\n`.
- **Causa raíz probable:** `internal/cli/check.go:24-27`:
  ```go
  var lineBreakEscaper = strings.NewReplacer(
      "\r\n", `\n`,
      "\n", `\n`,
      "\r", `\r`,
  )
  ```
  El patrón `\r\n` se evalúa antes y colapsa CRLF.
- **Repro:** `go test ./internal/cli -run TestCT15BugDiagMensajeCRLFColapsado -v`
- **Fix sugerido (sin aplicar):** no colapsar CRLF; escapar cada carácter por separado (`\r`→`\r`, `\n`→`\n`) o eliminar la entrada `\r\n` y dejar las dos individuales.
- **Test que queda fallando:** `TestCT15BugDiagMensajeCRLFColapsado`.

## 4. Ambigüedades y limitaciones (no bugs)

1. **Tab/backslash dentro del mensaje de diagnóstico:** el README y `issues.md` exigen escapar el path de `Diagnostic.File` y los newline/CR del mensaje; no piden tab/backslash dentro del mensaje. El comportamiento actual los deja crudos. Test de caracterización: `TestCT15DiagMensajeTabBackslashLimitacion`.
2. **`get --plain` con `Desc` sintética con newline:** rompe la línea. El parser no puede producir `desc` multilínea; es limitación del formateador, no bug de 11.1. Test: `TestCT15IndexSinteticosFueraDeContrato`.
3. **`Estado`/`ID`/`Symbol` sintéticos con newline:** los formateadores plain no los escapan; el parser no puede producirlos. Fuera del contrato 11.1.
4. **JSON con bytes UTF-8 inválidos:** `encoding/json` normaliza bytes inválidos a U+FFFD; el nombre real no puede conservarse en JSON. Limitación de JSON, documentada en `TestCT15JSONUTF8InvalidoLimitacion`.
5. **`:` en nombres de archivo:** `file:line` sigue siendo ambiguo; no se aborda en 11.1.
6. **D016/D112 con paths con newline:** la gramática de keys impide newline en `ID`; no son alcanzables por el parser. No se generaron rutas con newline desde el parser.
7. **Root/init/errores de uso con newline:** fuera del alcance de 11.1; no se consideran bugs en esta fase.
8. **CRLF dentro de `Diagnostic.File`:** sí se preserva correctamente con `EscapePath`; el bug es solo dentro del mensaje.

## 5. Casos verdes y evidencia

### 11.1 — Paths hostiles en consultas

Nombres reales probados (Linux):

- LF al inicio, medio y final; solo LF.
- CR; CRLF.
- tab; backslash; secuencia literal `\n`; comillas; coma; dos puntos; espacios.
- Unicode/emoji; bytes UTF-8 inválidos; 255 bytes; combinaciones newline+tab+backslash.
- Comandos: `ls`, `find`, `get`, `path`, `keys`, `keys --tree`, `ls --toon`, `find --toon`, `ls --json`, `find --json`, `get --json`, `keys --json`.
- Se verificó:
  - una línea por registro;
  - cantidad exacta de tabs/campos;
  - sin LF/CR/tab crudos dentro de campos;
  - decoder de referencia round-trip para plain;
  - parser de referencia TOON con 5 campos y round-trip;
  - JSON decodificado conserva el nombre cuando es UTF-8 válido;
  - paths normales byte a byte idénticos.

### Diagnósticos

- D007 con LF y CR en el mensaje: correctos.
- D008, D018, D103, D105 y D110 con paths/archivos hostiles: File escapado, una línea por diagnóstico y resumen intacto.
- Regresión de fixtures: `TestCT15RegresionErroresFixtures` recorre las 29 carpetas de `testdata/errores` y compara salida/exit contra `expected.txt` (+ pistas D011 y resumen).
- El único fallo es M1 (CRLF).

### Cache

- Path con LF/CR/tab/backslash: primera y segunda corrida dan bytes idénticos; `Check.CachePresent/Fresh=true`; el JSON del cache conserva la clave `src/<nombre>`.
- Cache corrupta: reconstruye sin aviso y salida estable.
- Cache read-only: la consulta sigue, sin error (skip si root).
- No se escribió `dicc/` ni `dicc.toml` por consultas.

### Límites

- 5.000 keys: `ls` 5.000 líneas; `keys --tree` 5.003 líneas.
- Descripción de 1 MiB: `ls` una línea y sin panic.
- 200+ diagnósticos: conteo exacto de líneas y resumen.
- Árbol de 20 segmentos: 20 nodos con indentación exacta y sufijo.
- Ruta D112 >200: warning exacto y una línea.
- Determinismo y regresión mínima de `testdata/ok`: check/index/status correctos.

### Fuzzing

- `FuzzEscapePath`: 2 s, 331.114 ejecuciones, PASS.
- `FuzzTOONField`: 2 s, 284.852 ejecuciones, PASS.

## 6. Inventario de tests

- `internal/index/ct15_escape_test.go`
  - `TestCT15IndexEscapePath`
  - `TestCT15IndexFormatosPathHostil`
  - `TestCT15IndexSinteticosFueraDeContrato`
  - `FuzzEscapePath`
  - `FuzzTOONField`
- `internal/cli/ct15_escape_test.go`
  - `TestCT15CLIConsultasPathHostil`
  - `TestCT15CLIDiagD007MensajeLFCR`
  - `TestCT15BugDiagMensajeCRLFColapsado` (falla intencionalmente)
  - `TestCT15CLIDiagArchivoHostil`
  - `TestCT15CLIDiagD018ArchivoHostil`
  - `TestCT15CLIDiagD103ArchivoHostil`
  - `TestCT15CLIDiagD105ArchivoHostil`
  - `TestCT15CLIDiagD110RaizConNewline`
  - `TestCT15CLICachePathHostil`
  - `TestCT15CLILimites`
  - `TestCT15CLID112RutaLarga`
  - `TestCT15DeterminismoYRegresionMinima`
  - `TestCT15RegresionErroresFixtures`
  - `TestCT15DiagMensajeTabBackslashLimitacion`
  - `TestCT15JSONUTF8InvalidoLimitacion`

No se modificó producción ni tests existentes.

## 7. diff original vs copia

`diff -rq` (excluyendo `.git`, `doc` y cache) solo muestra:

```
Only in /tmp/dicc-contratest-15/internal/cli: ct15_escape_test.go
Only in /tmp/dicc-contratest-15/internal/index: ct15_escape_test.go
```

## 8. No contaminación

- `testdata/` idéntico (hash arriba).
- El repositorio original no fue modificado salvo este informe.
- El único test que falla es el test mínimo del bug M1; con `-skip 'TestCT15Bug'` todo verde.

## 9. Revisión del informe (2026-12-03)

### M1: confirmado, severidad corregida a baja

- El hallazgo es real: `lineBreakEscaper` colapsaba CRLF en el mensaje de diagnóstico.
- No rompe el invariante “una línea por diagnóstico”; solo pierde fidelidad del escape en un
  mensaje D007 cuyo path ganador contiene CRLF. Severidad: **baja**, no media.
- Fix aplicado en `internal/cli/check.go`: se eliminó la entrada `"\r\n"`; CR y LF se escapan por
  separado y CRLF se preserva como `\r\n`.
- Tests de regresión: `TestFormatDiagnosticEscapaControlesEnLinea` (File y mensaje con LF/CR/CRLF)
  y `TestDiagnosticMensajeConPathNewline` ahora recorre LF, CR y CRLF.

### Correcciones al informe

- **JSON sobreafirmado:** el test CLI solo verificaba presencia de `"file"`; no decodificaba el
  valor. La ampliación sí decodifica `ls`, `find`, `get` y `keys`.
- **D110:** el test con root newline no prueba un `File` de D110 con controles; el nombre es
  engañoso. D110 siempre usa `.dicc-cache/model.json`.
- **Código muerto:** `TestCT15IndexFormatosPathHostil` tenía un loop vacío; no afecta el
  resultado, pero ensucia la evidencia.
- **D016/D112:** la conclusión “no alcanzables por key” es correcta; sus rutas generadas vienen de
  IDs y del campo `archivo` validado por taxonomía.

### Ampliación en `/tmp/dicc-contratest-15b`

Tests nuevos (todos verdes con `-count=1` y `-count=2`):

- `TestCT15bDirectorioConNewline`: newline en un componente de directorio, no solo en el nombre.
- `TestCT15bJSONValues`: decodifica `file` en `ls`, `find`, `get` y `keys`.
- `TestCT15bDiagD010ArchivoHostil` y `TestCT15bDiagD105ArchivoHostil`: D010/D105 con path de origen
  con newline.
- `TestCT15bMultiRegistroHostil`: dos registros, uno con path hostil; plain/TOON/JSON y árbol.
- `TestCT15bIndexMarkdownOrigenHostilLimitacion`: caracteriza una limitación **fuera de 11.1**:
  `internal/index/project.go:197` escribe `Origin.File` crudo en `- **Origen:**` del markdown
  generado, por lo que un filename con newline produce una línea extra en el `.md`. No es bug del
  contrato de consultas; requiere decisión propia.

## 10. Addendum: M1 corregido

- `TestCT15BugDiagMensajeCRLFColapsado` pasa en la copia refrescada.
- `gofmt -l internal cmd`, `go build ./...`, `go vet ./...` y `go test ./... -count=1/-2` verdes.
- README, `issues.md` y el plan documentan ahora que CRLF se preserva como `\r\n`.
- La limitación del markdown generado queda documentada arriba; no se modificó `project.go`.
