# Contratest adversarial — dicc v5, fase 12 (keys + status)

Copia de trabajo: `/tmp/dicc-contratest-f12` (repositorio original intacto salvo este informe).
Fecha: 2026-12-03. Entorno: Linux amd64, Go 1.27.4, uid 1000, umask 022.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f12 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f12
cd /tmp/dicc-contratest-f12
gofmt -l internal cmd
go build ./...
go vet ./...
go test ./... -count=1
go test ./... -count=1 -skip 'TestKeyStatusCTBug'
go test ./... -count=2 -skip 'TestKeyStatusCTBug'
go test ./internal/cli -run 'TestKeyStatusCT' -count=1 -v
```

- Tests de contratest: **14** funciones `TestKeyStatusCT...` en `internal/cli/keys_status_contratest_test.go`, **41** entradas `=== RUN` con subtests.
- Resultado: **12 pass, 2 fail**, los dos tests de bug intencionales. Con `-skip 'TestKeyStatusCTBug'`: suite completa verde; `-count=2 -skip ...` también verde. `gofmt -l internal cmd` sin salida; `go build` y `go vet` verdes.
- **2 bugs de I/O confirmados en `status`**: ambos tragan errores de lectura y devuelven un estado exit 0 en lugar del exit 2 que exige §9.6.
- No se modificó producción. En la copia solo se agregó `keys_status_contratest_test.go`. En el original solo se agregó este informe.
- `testdata/` quedó idéntico: hash SHA-256 del listado antes y después `e18f1b88a1f46b98a512a300b39f59825db77e54cb550c8274613e6c1b14b7e6`.
- `diff -rq` original vs copia (excluyendo `.git`, `doc`) solo muestra `internal/cli/keys_status_contratest_test.go`.

## 2. Hallazgos por severidad

### Medio — M1. `status` convierte un generado no legible en DESACTUALIZADO exit 0

- **Spec/decisión:** §9.6, Exit 2: “`--root` inválido o error de I/O”. El foco 5 del encargo pide probar permisos de lectura/I-O. Un `ReadFile` con EACCES es error de I/O, no un archivo desactualizado.
- **Causa:** en `runStatus`, el bucle de comparación hace:
  ```go
  b, err := os.ReadFile(joinRoot(root, ruta))
  if err != nil || string(b) != contenido { upToDate = false; break }
  ```
  Cualquier error, incluido EACCES/EISDIR, se trata como “no actualizado”.
- **Fixture mínimo:** copiar `testdata/ok`, correr `index`, chmod 000 sobre `dicc/DOM/SUB/CORE.md`.
- **Esperado:** `status --json --root <root>` → exit 2, stdout vacío, stderr no vacío.
- **Real:** exit 0, JSON con `"estado": "DESACTUALIZADO"`, `archivos_md: 4`, stderr vacío.
- **Repro:** `go test ./internal/cli -run TestKeyStatusCTBugStatusIOGenerado -v`
- **Fix sugerido:** distinguir `os.IsNotExist(err)` (entonces DESACTUALIZADO) de otros errores (imprimir en stderr y salir 2); propagar el error desde el bucle de comparación.
- **Test dejado fallando:** `TestKeyStatusCTBugStatusIOGenerado`.

### Medio — M2. `status` ignora errores de `WalkDir` al contar `.md` en `dicc/`

- **Spec/decisión:** §9.6, Exit 2 por error de I/O; foco 5 del encargo.
- **Causa:** `countMD` hace `_ = filepath.WalkDir(...)`; si un subdirectorio de `dicc/` no se puede recorrer, devuelve un conteo parcial y el estado puede calcularse igualmente.
- **Fixture mínimo:** copiar `testdata/ok`, `index`, crear `dicc/EXTRA` y chmod 000. Los archivos generados son legibles, por lo que el caso aísla el error de recorrido.
- **Esperado:** `status --json --root <root>` → exit 2, stdout vacío, stderr no vacío.
- **Real:** exit 0, JSON con `"estado": "OPERATIVO"` y `archivos_md: 4`.
- **Repro:** `go test ./internal/cli -run TestKeyStatusCTBugStatusIODiccSubdir -v`
- **Fix sugerido:** que `countMD` devuelva `error`; `runStatus` propague cualquier error que no sea `IsNotExist` del raíz como exit 2 en stderr. Mantener el tratamiento de `dicc/` ausente.
- **Test dejado fallando:** `TestKeyStatusCTBugStatusIODiccSubdir`.

## 3. Ambigüedades y decisiones observadas (no bugs)

1. **Sufijo del árbol con DOS espacios** antes de `file:line` (decisión aprobada), frente al texto “tres espacios” de §9.5.
2. **`--plain` rechazado en `keys`/`status`**; formato permitido es `--json`; `keys` además `--tree`.
3. **`status` crea cache** al ejecutar Check; no escribe `dicc/` ni `dicc.toml`.
4. **CachePresent/Fresh se calculan antes de refrescar**: primera corrida sin cache muestra `❌ ausente`; segunda muestra `✅ presente, fresco`.
5. **`dicc/` como archivo** se considera presente, `archivos_md: 0` y genera DESACTUALIZADO si Generated no es vacío.
6. **Root con `..` o symlink final** se rechaza; root con symlink intermedio y directorio real final funciona.
7. **Warnings solos no cambian el estado**; D103 orphan no genera DESACTUALIZADO.
8. **Errores de lectura**: M1/M2 quedan como bugs por §9.6, no como ambigüedad.
9. **`issues.md` pendiente [11.1]** (newlines) queda fuera de alcance.
10. **Históricos de fases 8/9** sobre cache quedaron desactualizados.
11. **`gofmt -l .`** falla por `testdata/errores/D018`; gate válido `gofmt -l internal cmd`.
12. **`status` con `dicc/` symlink o nombres con newline** no se probó; no está en las decisiones.

## 4. Casos verdes (evidencia A–S)

### keys

- **A. Plain fixture:** exacto, tab, orden ALFA/BETA/GAMMA y líneas `src/main.go:13/17/23`.
- **B. Tree fixture:** exacto con 2 espacios por nivel y dos espacios antes de cada `file:line`.
- **C. Tree con key prefijo y hijos:** `A.B.C.D` + `A.B.C.D.E` produce nodo key con su sufijo y el hijo con indentación adicional; hermanos ordenados; sin línea de raíz.
- **D. Vacío:** plain/JSON/tree → stdout vacío, stderr exacto `no se encontraron claves //dicc:key\n`, exit 0; sin cache.
- **E. JSON:** array con `id,file,line`, indent 2, `\n` final, sin `desc`/`estado`.
- **Flags:** válidos `keys`, `--json`, `--tree`, repetidos idempotentes y `--root`/`--root=`; inválidos `--plain`, `--toon`, `--tree --json`, `--json --tree`, `--no-cache`, extra, `--root` sin valor, flags antes del comando, `--`, `-x`, `Run(nil)` → exit 2, stdout vacío, stderr no vacío.
- **Semántica:** duplicados D007 muestran la ganadora; keys inválidas ausentes; keys fuera de taxonomía visibles sin `dicc.toml`; `dicc.toml` inválido ignorado; vars por key; tree sin raíz.
- **Avisos/cache:** errores de Load → una sola línea `aviso: ...`; warnings solos → stderr vacío; keys crea cache y no crea `dicc/`; cache corrupto D110 se reconstruye sin aviso; cache/root read-only no rompen keys.

### status

- **F. Estado 1:** root vacío; JSON 9 campos, ceros, `validacion:null`, cache false/false; plain exacto con `❌ ausente`, `Validación:             n/a`, `Estado: SIN CONFIGURAR`, `Sugerencia: dicc init`; exit 1.
- **G. Estado 2:** `.go` con directiva sin toml; `CÓDIGO SUELTO`, validacion null/n/a, sugerencia `dicc keys --tree y completar dicc.toml`, exit 1; precede a CON ERRORES.
- **H. Estado 3:** D001/D012 con toml; `CON ERRORES`, `validacion.errores>0`, sugerencia `dicc check`, exit 1, sin imprimir `error D`.
- **I. Estado 4:** esqueleto de init sin código; `TAXONOMÍA SOLA`, `validacion {0,0}`, sugerencia `escribir //dicc:* en el código`, exit 1; precede a LISTO.
- **J. Estado 5:** copia de `testdata/ok` sin indexar; `LISTO PARA INDEXAR`, `dicc_dir false/0`, código 4/4/0 (100%), 15/1/1, sugerencia `dicc index`, exit 0. Primera corrida cache false/false; segunda true/true.
- **K. Estado 6:** indexar y modificar/borrar un generado; `DESACTUALIZADO`, sugerencia `dicc index`, exit 0.
- **L. Estado 7:** indexar sin tocar; layout exacto de §9.6 con 2 dominios/3 subdominios/4 conceptos, cache fresco, 4 `.md`, 4/4/0, 15/1/1, 0/0, sin sugerencia.
- **M. Orphan:** D103 tras index → OPERATIVO, `dicc/ ✅ presente (5 archivos .md)`, `0 errores, 1 warnings`.
- **N. JSON estado 7:** 9 campos en orden, valores 2/3/4, true/true, true/4, 4/4/0, 15/1/1, validacion `{0,0}`, `\n` final.
- **Stats:** percentages 1/3→33%, 2/3→67%, 1/6→17%, 0→0%, 100%; assets repetidos cuentan 1; variables 2; duplicados 1 clave; `archivos_md` recursivo (5 con orphan anidado); `_test.go` excluido; dominios/subdominios/conceptos 2/3/4.
- **Comparación:** generado faltante/modificado → DESACTUALIZADO; orphan → OPERATIVO; `dicc/` vacío → DESACTUALIZADO; `dicc/` archivo → presente/0 y DESACTUALIZADO; ausente de un generado no es I-O.
- **Cache:** corrupta D110 no rompe, cuenta warning y reconstruye; versión inválida muestra `presente, desactualizado` y repara; cache read-only no rompe; root read-only no rompe; status no crea `dicc/` ni modifica `dicc.toml`.
- **Formato:** layout exacto de estados 1, 2, 4, 7; marcadores/sugerencias; JSON sin omitempty y `validacion:null` en 1/2; default plain.
- **Root/streams/exits:** root inválido/archivo/symlink/`..` → exit 2, stdout vacío, stderr no vacío; symlink intermedio aceptado; exits 1/1/1/1/0/0/0; resultados stdout y errores stderr.
- **Determinismo:** dos copias y dos corridas de `status`/`keys` producen bytes idénticos.

## 5. Tests dejados en la copia

- `/tmp/dicc-contratest-f12/internal/cli/keys_status_contratest_test.go` — 14 funciones `TestKeyStatusCT...`, 41 entradas con subtests.
- Tests que fallan intencionadamente (bugs confirmados):
  - `TestKeyStatusCTBugStatusIOGenerado`
  - `TestKeyStatusCTBugStatusIODiccSubdir`
- Con `-skip 'TestKeyStatusCTBug'` la suite completa es verde.
- No se modificó producción ni los tests existentes del repositorio original.

## 6. Addendum 12.1 (2026-12-03)

Bugs **M1** y **M2** corregidos en `internal/cli/status.go`:

- `countMD` ahora devuelve error; un error de `WalkDir` o `Stat` distinto de ausencia produce
  stderr + exit 2. `dicc/` ausente no da error; si es archivo y no hay generados, tampoco se
  compara; con generados, el `ReadFile` da ENOTDIR → exit 2 (corrige la ambigüedad #5 previa).
- La comparación con `Generated` distingue `IsNotExist` (DESACTUALIZADO, exit 0) de otros errores
  de `ReadFile` (stderr + exit 2).
- Regresiones nuevas: generado sin permisos, subdirectorio de `dicc/` sin permisos, generado como
  directorio, y generado ausente que sigue en DESACTUALIZADO (skip con euid 0).

Los tests `TestKeyStatusCTBugStatusIOGenerado` y `TestKeyStatusCTBugStatusIODiccSubdir` pasan;
la suite completa (con y sin `-skip`) y el gate son verdes. Las ambigüedades restantes del informe
se mantienen sin cambio.
