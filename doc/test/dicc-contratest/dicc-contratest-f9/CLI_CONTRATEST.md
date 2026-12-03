# Contratest adversarial — dicc v5, fase 9 (CLI base + golden)

Copia de trabajo: `/tmp/dicc-contratest-f9` (repositorio original intacto salvo este informe).
Fecha: 2026-12-01.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f9 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f9
cd /tmp/dicc-contratest-f9
gofmt -l internal cmd
go build ./... && go vet ./... && go test ./... -count=1   # gate base: ok
go test ./internal/cli -run TestCLICT -v
```

- Tests de contratest: **23** en `internal/cli/cli_contratest_test.go`, todos verdes.
- Gate base: `gofmt -l internal cmd` limpio, `go build ./...`, `go vet ./...` y
  `go test ./... -count=1` limpios.
- `cli_test.go` existente sigue verde; no se modificó.
- **No se encontraron bugs confirmados.** Los puntos sorpresivos se listan como ambigüedades.
- No se modificó producción; los tests quedaron solo en la copia.

## 2. Hallazgos

Ningún bug confirmado contra §5.4, §7.6, §9.1–§9.4 y §11.1.

## 3. Ambigüedades de la spec (comportamiento real verificado)

1. **Flags antes del comando.** `Run(["--root", R, "check"])` → exit 2, stderr no vacío, stdout vacío.
   Decisión fijada: el comando va primero.
2. **Root final como symlink a directorio.** `validateRoot` lo acepta (`os.Stat`), pero
   `ScanFiles`/`WalkDir` no siguen el symlink raíz y ven 0 archivos. En una copia de `testdata/ok`
   enlazada: `check` → 4 D104 (conceptos sin claves), `0 errores, 4 warnings`, exit 0; `index` →
   `dicc/: 0 escritos, 0 sin cambios`, exit 0, sin crear `dicc/`.
3. **`init` con symlink roto de `dicc.toml`.** `os.Stat` reporta “no existe” y `WriteFile` sigue el
   symlink: si el padre del destino existe, crea ese destino (posiblemente fuera del root) y dice
   “creado”; si el padre no existe, exit 2. Riesgo de symlink/path traversal menor; la spec no lo
   define.
4. **`dicc.toml` existente como directorio.** `init` dice “ya existe”, exit 0 y no lo toca
   (decisión fijada). `check`/`index` sobre ese root dan exit 2 (I/O de `LoadTaxonomy`).
5. **Archivo existente idéntico.** `index` no lo toca; si tenía modo 0600, conserva 0600. El modo
   0644 se aplica solo al reescribir contenido distinto.
6. **Error de escritura en `index`.** Imprime diagnósticos y resumen en stdout, luego el error en
   stderr y exit 2; los archivos escritos antes del fallo quedan (sin rollback). Es el
   comportamiento esperado de §7.6.
7. **`gofmt -l .` falla por `testdata/errores/D018` (Go inválido a propósito); el gate válido es
   `gofmt -l internal cmd`.**
8. **Cache:** `--no-cache` se acepta y se ignora en el paso 9; no se crea `.dicc-cache/`. D110
   sigue diferido al paso 10.
9. **Golden generado por la implementación.** Se verificó independientemente: 4 archivos,
   15 keys, títulos `# ...`, EOF `...\n\n---\n` (un solo `\n` final), sin prefijo `dicc/`.

## 4. Casos que pasaron (evidencia)

### Flags/usage
- `Run(nil)`, comando desconocido y `Check` (case) → exit 2, stderr no vacío, stdout vacío.
- `--root` antes del comando → exit 2.
- `--root R1 --root R2` → gana R2 (verificado con root bueno y malo).
- `--no-cache --no-cache` en check e index → aceptado.
- `--`, `-x`, `--root` sin valor, `--root --no-cache` → exit 2.
- `--root=<R>` y `--root <R>` → equivalentes.

### init
- Esqueleto exacto e idempotente; no crea `dicc/` ni `.dicc-cache/`.
- No modifica `dicc.toml` existente con contenido custom.
- Root inexistente, archivo y `--root=` vacío → exit 2.
- `dicc.toml` directorio → “ya existe”, exit 0, sin cambios.
- Root symlink a directorio → escribe en el destino; symlink roto → comportamiento documentado.

### check
- `init` + check sin código → `0 errores, 0 warnings`, exit 0.
- Sin `dicc.toml` + 1 key → D011-A + 5 líneas de Hint con dos espacios + resumen, exit 1, sin D013.
- `dicc.toml` vacío + 1 key → D011-B + hint + resumen, exit 1, sin D013/D104.
- D010/D018 → formato `<archivo>:<línea>: <severidad> <código>: <mensaje>`.
- Warnings solos (D103, D104) → exit 0.
- No escribe `dicc/` ni `.dicc-cache/`; root inválido/archivo → exit 2 con stdout vacío.

### index
- Golden de `testdata/ok`: 4 archivos, árbol idéntico a `expected/`, `4 escritos, 0 sin cambios`.
- Segunda corrida: `0 escritos, 4 sin cambios`.
- Archivo modificado: `1 escritos, 3 sin cambios`; contenido restaurado.
- Archivo idéntico con modo 0600: no se toca, modo conservado; reescritura → 0644.
- Sin `.dicc-tmp-*` residuales.
- `dicc/huerfano.md` (D103): warning, 4 escritos, huérfano intacto.
- Errores D010/D016/D018/D011-ausente/D011-vacio → exit 1, sin escribir.
- Warnings solos D103/D104/D111/D112 → exit 0 y escribe.
- `Generated` vacío → `0 escritos, 0 sin cambios`, sin crear `dicc/`.
- `dicc` como archivo → exit 2 (I/O de escritura), con reporte previo en stdout.
- `dicc.toml` como directorio → exit 2.
- Permisos 000 en `dicc.toml` o `.go` → exit 2 (skip con euid 0).

### Determinismo/robustez
- Dos `check` y dos `index` sobre la misma copia → mismos diagnósticos y mismo árbol.
- Root vacío, sin `.go`, symlinks y errores de I/O → sin panic.
- Golden: 4 archivos, 15 keys, EOF y títulos verificados byte a byte.

## 5. Tests dejados en la copia

- `/tmp/dicc-contratest-f9/internal/cli/cli_contratest_test.go` — 23 tests (`TestCLICT...`).
- No se copiaron al repositorio original y no se tocó `cli_test.go` ni producción.

## 6. Addendum 9.1 — resolución de riesgos (2026-12-01)

Riesgos resueltos en `internal/cli/cli.go`, `init.go` y `internal/index/scan.go`:

- **Root symlink final:** `validateRoot` y `ScanFiles` usan `os.Lstat` y lo rechazan (exit 2). Un
  root con symlinks intermedios y directorio real final sigue válido.
- **`init` con symlink roto:** usa `os.Lstat`; cualquier entrada existente (archivo, directorio o
  symlink, incluso roto) cuenta como “ya existe”, exit 0, sin seguir el symlink. La creación usa
  `O_CREATE|O_EXCL` y elimina el archivo si la escritura falla.
- Pruebas permanentes: `internal/cli/cli_regression_test.go` y
  `internal/index/scan_regression_test.go`.
- Se reejecutó el contrattest con las expectativas actualizadas (23 tests) y el gate completo:
  `gofmt -l internal cmd`, `go build ./...`, `go vet ./...` y `go test ./... -count=1` verdes.

Decisiones que se mantienen: flags antes del comando → exit 2; `dicc/` con symlinks internos se
documenta; archivo generado idéntico conserva su modo; error de escritura en `index` puede dejar
archivos previos; D110/cache siguen para el paso 10.
