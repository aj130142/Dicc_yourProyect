# Contratest adversarial — dicc v5, fase 9.1 (hardening CLI)

Copia de trabajo: `/tmp/dicc-contratest-f9-1` (repositorio original intacto salvo este informe).
Fecha: 2026-12-01. Entorno: Linux amd64, Go 1.27.4, uid 1000, umask 022.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f9-1 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f9-1
cd /tmp/dicc-contratest-f9-1
gofmt -l internal cmd
go build ./...
go vet ./...
go test ./... -count=1
go test ./... -count=1 -skip 'TestCLI91CTBug'
go test ./internal/cli -run 'TestCLI91CT' -count=1 -v
```

- Tests de contratest: **26** funciones `TestCLI91CT...` en `internal/cli/cli_9_1_contratest_test.go`, **77** entradas `=== RUN` con subtests.
- Resultado: **23 pass, 2 fail, 1 skip** (el skip es el helper de `RLIMIT_FSIZE`, que solo actúa cuando el test padre lo invoca como subproceso).
- Con `-skip 'TestCLI91CTBug'`: `ok dicc/internal/cli` y `ok dicc/internal/index`. `gofmt -l internal cmd` sin salida; `go build` y `go vet` verdes.
- Suite completa sin skip: fallan exactamente los dos tests de bug intencionales (`TestCLI91CTBugRootSymlinkTrailingSlash`, `TestCLI91CTBugRootSymlinkDotDot`).
- **2 bugs de seguridad confirmados**: el rechazo de root symlink final se puede saltear con rutas que terminan en `/`, `/.`, `//`, `/./` y con `link/..`. Ambos afectan `init`, `check`, `index` y la API directa `ScanFiles`/`Load`/`Check`.
- No se modificó producción. En la copia solo se agregó `cli_9_1_contratest_test.go`. En el original solo se agregó este informe.
- `testdata/` quedó idéntico: hash SHA-256 del listado antes y después `830986a299feec559402f93912538875ab5944be67768a5ba8004d1ad704227b`.
- `diff -rq` original vs copia (excluyendo `.git`, `doc`) solo muestra `internal/cli/cli_9_1_contratest_test.go`.

## 2. Hallazgos por severidad

### Alto — A1. Root symlink final con separadores/puntos finales se acepta

- **Decisión/spec:** addendum 9.1 del contratest anterior: “Root symlink final: `validateRoot` y `ScanFiles` usan `os.Lstat` y lo rechazan”; §9.1/§9.2 exigen root inválido → exit 2, stderr no vacío, stdout vacío. El enfoque B del encargo pide `link/`, `link/.`, `link//` con exit 2.
- **Causa:** `validateRoot` y `ScanFiles` llaman `os.Lstat(root)` sin normalizar. En Linux, `lstat("link/")`, `lstat("link/.")` y `lstat("link//")` resuelven el symlink final antes de la llamada (comportamiento de trailing slash / punto final) y devuelven el directorio destino, no el symlink. La validación lo acepta y `init` escribe a través del symlink.
- **Fixture mínimo:**
  ```
  base/real/            (directorio real)
  base/link -> real     (symlink)
  ```
- **Esperado:** `init|check|index --root base/link/` (y `/.`, `//`, `/./`) → exit 2, stdout vacío, stderr no vacío, `base/real` sin cambios. API: `ScanFiles`/`Load`/`Check` con error.
- **Real:** `init --root base/link/` → exit 0, `dicc.toml creado en base/link/dicc.toml`, crea `base/real/dicc.toml`; `check` e `index` → exit 0; `ScanFiles`, `Load` y `Check` aceptan la ruta. El snapshot de `base/real` cambia.
- **Repro:** `go test ./internal/cli -run TestCLI91CTBugRootSymlinkTrailingSlash -v`
- **Fix sugerido (sin aplicar):** normalizar con `filepath.Clean(root)` antes de `os.Lstat` en `validateRoot` y `ScanFiles` (esto cubre `link/`, `link/.`, `link//`). Para `link/..`, `Clean` deja el padre; ver A2.

### Alto — A2. Root `link/..` se acepta y escribe en el padre del destino

- **Decisión/spec:** addendum 9.1 (root symlink final rechazado) y encargo B: `link/..` debe dar exit 2.
- **Causa:** `os.Lstat("link/..")` resuelve `link` como componente intermedio y devuelve el directorio padre del destino, que no es symlink. La validación lo acepta y el root efectivo cambia de `real` a su padre.
- **Fixture mínimo:** `base/real/`, `base/link -> real`.
- **Esperado:** `init|check|index --root base/link/..` → exit 2, stdout vacío, stderr no vacío, `base` sin cambios. API con error.
- **Real:** `init` → exit 0 y `dicc.toml creado en base/dicc.toml` (no en `base/real`); `check` e `index` → exit 0; `ScanFiles`, `Load` y `Check` aceptan. El snapshot de `base` cambia.
- **Repro:** `go test ./internal/cli -run TestCLI91CTBugRootSymlinkDotDot -v`
- **Fix sugerido (sin aplicar):** además de `filepath.Clean`, rechazar roots cuyo camino contenga un segmento `..` (al menos el final), o comparar el root efectivo contra una resolución controlada que no permita atravesar un symlink con `..`. La spec no define este caso; el encargo B sí exige exit 2.

## 3. Ambigüedades y decisiones observadas (no bugs)

1. **`link/`, `link/.`, `link//`, `link/..`:** el kernel resuelve el symlink antes de `os.Lstat`; no es un error de `Lstat` en sí, sino de no normalizar/rechazar la forma. Los tests de bug quedan fallando.
2. **`link/../link`:** `os.Lstat` ve el symlink final y lo rechaza; no es bypass.
3. **Symlink intermedio:** `linkParent -> base`, root `linkParent/real`, con variantes `real`, `real/`, `real/.`, `real//`: aceptado y funcional. `init` crea `base/real/dicc.toml`; `index` escribe `base/real/dicc/`; no escribe en `base/`.
4. **Symlink final a archivo o roto:** rechazado (exit 2); `linkFile/`, `linkRoto/`, `chain` también.
5. **`dicc.toml` symlink roto:** `init` dice “ya existe”, exit 0, no crea el target, con padre existente o inexistente. El archivo queda inservible; es la decisión fijada.
6. **`dicc.toml` symlink a archivo/directorio/cadena:** “ya existe”, exit 0, destino intacto.
7. **Hardlink:** `init` ve el archivo y no lo toca; el target externo conserva contenido.
8. **`init` con `dicc.toml` regular/directorio/modo 000:** “ya existe”, sin cambios; el directorio sigue siendo directorio.
9. **`init` ausente:** esqueleto exacto §9.3, modo 0644 (test con `umask 0`), sin `dicc/` ni `.dicc-cache/`.
10. **Fallo de escritura de `init`:** con `RLIMIT_FSIZE` en subproceso, `init` sale con exit 2, stderr no vacío y elimina el archivo parcial. El helper ignora `SIGXFSZ`.
11. **Carrera `Lstat → OpenFile`:** 16 goroutines sobre el mismo root: todas exit 0, exactamente una “creado”, esqueleto final exacto, sin temporales. `O_EXCL` cubre la carrera básica; no se reprodució un TOCTOU de root reemplazado entre `validateRoot` y `OpenFile`.
12. **`dicc/` con symlink interno:** no endurecido por decisión. Con `dicc/API -> fuera/API` y `fuera/API` existente, `index` escribe `fuera/API/V1/HTTP.md`. Con el symlink colgante, `MkdirAll` falla con `file exists` y `index` sale 2 sin escribir fuera.
13. **Archivo generado como symlink a fuera:** si el contenido difiere, `index` reemplaza el symlink dentro del root y no escribe el target externo; si coincide, no lo toca.
14. **Archivo generado idéntico conserva modo; reescritura distinta queda 0644.**
15. **Error de escritura en `index` sin rollback; archivos previos pueden quedar escritos.**
16. **`--no-cache` ignorado; D110/cache para el paso 10.**
17. **Flags antes del comando → exit 2; `--`, flags desconocidos, `--root` sin valor y `--root=` → exit 2.**
18. **`gofmt -l .` falla por `testdata/errores/D018`; el gate válido es `gofmt -l internal cmd`.**
19. **Tests de permisos:** se saltan si `euid == 0`; en este entorno (uid 1000) corren.

## 4. Casos verdes (evidencia)

### A–D. Root symlink final

- `link`, `chain`, `linkFile`, `linkFile/`, `linkRoto`, `linkRoto/`, `link/../link`: exit 2, stdout vacío, stderr no vacío, sin escrituras; variantes `--root` y `--root=` incluidas.
- Rutas relativas `link`, `./link`, `link/../link` desde el cwd: exit 2.
- API: `ScanFiles`, `Load` y `Check` con `link` y `link/../link` devuelven error.
- Los bypass de `link/`, `link/.`, `link//`, `link/./` y `link/..` quedan documentados como bugs A1/A2.

### E. Symlink intermedio

- `linkParent -> base`, root `linkParent/real` y variantes con `/`, `/.`, `//`: `init` crea `base/real/dicc.toml`, `check` 0/0, `index` no escribe en `base/`.
- Copia de `testdata/ok` en `base/real`: `index` produce el golden en `base/real/dicc/`.
- Root con symlink intermedio y final symlink (`linkParent/realLink`): exit 2.

### F–I. `init` con symlinks y existentes

- Symlink roto (padre existente/inexistente): exit 0, “ya existe”, target no creado, snapshot intacto.
- Symlink a archivo/directorio/cadena: exit 0, destino intacto.
- Regular, directorio, hardlink, modo 000: exit 0, sin cambios.
- Ausente: esqueleto exacto, 0644, sin `dicc/` ni cache.

### J. Regresión fase 9

- `init` normal e idempotente con mensajes exactos; `check` tras init → 0/0.
- D011-A con hint de 5 líneas; D011-B con hint; D010/D016/D018 exactos; D104/D108/D109 sin línea y exit 0.
- `index` golden 4/0; segunda 0/4; archivo modificado 1/3; huérfano D103 no se borra; errores D010/D016/D011/D018 no escriben; D103/D111/D112 escriben; `Generated` vacío no crea `dicc/`; sin `.dicc-tmp-*` ni `.dicc-cache/`.
- Flags inválidos y aceptados; `--no-cache` ignorado.

### K. Seguridad exótica

- `dicc/API` symlink a directorio externo existente: `index` escribe fuera (configuración exótica no endurecida).
- `dicc/API` symlink colgante: `index` exit 2 por `mkdir ... file exists`, sin escritura externa.
- Archivo generado symlink a fuera: el target externo no se escribe; el root queda con el archivo regular golden.

### L. Invariantes

- `init`/`check` no crean `dicc/` ni `.dicc-cache/`; `index` no borra.
- Dos corridas de `check`/`index` sobre la misma copia dan el mismo resultado.
- Sin panics con symlinks rotos, cadenas, `link/..`, `--root` vacío y rutas raras.
- `testdata/` sin cambios (hash idéntico); original vs copia solo difieren por el test nuevo.

## 5. Tests dejados en la copia

- `/tmp/dicc-contratest-f9-1/internal/cli/cli_9_1_contratest_test.go` — 26 funciones `TestCLI91CT...`, 77 entradas con subtests.
- Tests que fallan intencionadamente (bugs confirmados, sin arreglar producción):
  - `TestCLI91CTBugRootSymlinkTrailingSlash`
  - `TestCLI91CTBugRootSymlinkDotDot`
- Con `-skip 'TestCLI91CTBug'` la suite completa es verde.
- No se modificó producción ni los tests existentes del repositorio original.

## 6. Addendum 9.2 — bypass corregido (2026-12-01)

Bugs **A1** y **A2** corregidos en `internal/cli/cli.go` y `internal/index/scan.go`:

- `normalizeRoot` y `ScanFiles` rechazan root vacío y cualquier componente `..`, normalizan con
  `filepath.Clean` y aplican `os.Lstat` sobre la ruta limpia. `Run` usa la ruta normalizada en
  `init`/`check`/`index`; `ScanFiles` recorre la ruta normalizada.
- Variantes `link/`, `link/.`, `link//`, `link/./` y `link/..` → exit 2, stderr no vacío, stdout
  vacío, sin escrituras en el destino; `Load`/`Check` directos también dan error.
- Un root con symlinks intermedios y directorio final real (`linkParent/real`, `real/`, `real/.`,
  `real//`) sigue aceptado y funcional.
- Pruebas permanentes nuevas en `internal/cli/cli_regression_test.go` y
  `internal/index/scan_regression_test.go`.
- Contrattest 9.1: `TestCLI91CTBugRootSymlinkTrailingSlash` y
  `TestCLI91CTBugRootSymlinkDotDot` ahora pasan; suite completa verde. Gate
  `gofmt -l internal cmd`, build, vet y test limpios.

Nueva decisión: se rechaza **cualquier** componente `..` en el root (rutas limpias o absolutas).
El resto de las ambigüedades del informe (symlinks internos de `dicc/`, `init` con symlink roto,
modo de archivo idéntico, error de escritura sin rollback, flags antes del comando, D110/cache)
se mantiene.
