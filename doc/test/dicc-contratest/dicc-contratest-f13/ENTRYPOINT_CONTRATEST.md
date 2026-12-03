# Contratest adversarial — dicc v5, fase 13 (entrypoint / binario real)

Copia de trabajo: `/tmp/dicc-contratest-f13` (repositorio original intacto salvo este informe).
Fecha: 2026-12-03. Entorno: Linux amd64, Go 1.27.4, uid 1000, umask 022.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f13 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f13
cd /tmp/dicc-contratest-f13
gofmt -l internal cmd
go build ./...
go vet ./...
go test ./... -count=1
go test ./... -count=2
go test ./cmd/dicc -run 'TestMainCT' -count=1 -v
```

- Tests de contratest: **10** funciones `TestMainCT...` en `cmd/dicc/main_contratest_test.go`, **10** entradas `=== RUN`.
- Resultado: **10 pass, 0 fail, 0 skip**. Suite completa `ok dicc/cmd/dicc`, `ok dicc/internal/cli`, `ok dicc/internal/index`; `-count=2` también verde.
- **No se confirmó ningún bug** en el cableado del binario, `main.go`, los exit codes reales, los streams ni el flujo end-to-end.
- No se modificó producción ni `cmd/dicc/main_test.go`. En la copia solo se agregó `main_contratest_test.go`. En el original solo se agregó este informe.
- `testdata/` quedó idéntico: hash SHA-256 del listado antes y después `e18f1b88a1f46b98a512a300b39f59825db77e54cb550c8274613e6c1b14b7e6`.
- `diff -rq` original vs copia (excluyendo `.git`, `doc`) solo muestra `cmd/dicc/main_contratest_test.go`.

## 2. Hallazgos por severidad

**Ningún bug confirmado.** No quedó ningún test fallando intencionalmente.

### Contexto de bugs previos

Los bugs de I/O de `status` documentados en la fase 12 pertenecen a la lógica de `cli.Run`, no al cableado del binario; no se re-testearon en esta fase. Si se invocaran mediante el binario, heredarían ese comportamiento ya reportado.

## 3. Ambigüedades observadas (no bugs)

1. `cmd/dicc/main_test.go` compila con `go build`; si no hay toolchain/PATH el test no aplica.
2. `go install` depende de `GOBIN`/PATH y del nombre del paquete `cmd/dicc`.
3. No hay manejo de señales/SIGINT; la spec no lo pide.
4. `main` usa `os.Exit`: no hay defers ni cleanup, pero no hay recursos abiertos.
5. Ejecutar sin `--root` en un cwd inesperado usa ese cwd; es el contrato.
6. `os.Args[0]` no se usa; el binario puede renombrarse.
7. `go run` no se usa para verificar exit codes porque puede enmascararlos.
8. Cache/root read-only pueden no actualizar cache; no es error del binario.
9. Concurrencia sin locking: se documenta; no se exigió un estado de cache determinista.
10. Fase 14/README e históricos de contratest no están en alcance.
11. `gofmt -l .` falla por `testdata/errores/D018`; gate válido `gofmt -l internal cmd`.

## 4. Casos verdes (evidencia A–M)

- **Build:** `go build -o <tmp>/dicc ./cmd/dicc` desde la raíz → binario existe, ejecutable; sin args → exit 2, stdout vacío, stderr con `Usage:`.
- **Install:** `GOBIN=<tmp> go install ./cmd/dicc` → `<tmp>/dicc` ejecutable; `init --root <proyecto>` funciona. Copiar el binario a otro directorio y ejecutarlo con root absoluto da el mismo resultado.
- **A. Sin args:** exit 2, stdout `""`, stderr con `Usage:`.
- **B. Inválidos:** `nope`, `CHECK`, `--root R check`, `check --`, `check -x`, `--root` sin valor, `--root=`, `ls foo`, `find a b`, `get a b`, `path a b`, `find ""`, formatos inválidos → exit 2, stdout vacío, stderr no vacío.
- **C. Init:** temp vacío → exit 0 y `dicc.toml creado en <ruta>`; segunda corrida → “ya existe”, contenido idéntico.
- **D. Check:** sin toml + key → exit 1, D011-A + pistas + resumen en stdout, stderr vacío; proyecto OK → exit 0 `0 errores, 0 warnings`; root inválido/archivo/symlink/`..` → exit 2.
- **E. Index:** OK → exit 0, `dicc/: N escritos...`, crea `dicc/`; segunda → `0 escritos`; D010/D016/D011-ausente/D018 → exit 1, sin `dicc/`.
- **F. Status:** vacío → 1/SIN CONFIGURAR; código suelto → 1/CÓDIGO SUELTO; con error → 1/CON ERRORES; taxonomía sola → 1/TAXONOMÍA SOLA; ok sin indexar → 0/LISTO; indexado → 0/OPERATIVO; modificado → 0/DESACTUALIZADO.
- **G. Consultas:** `ls --json` JSON válido exit 0; `find HTTP --json`; `find --json HTTP`; `keys --tree`; `ls --toon` header `keys[15]{...}`; `get API.V1.HTTP.GET`; `path`; missing exacto `key "NO.EXISTE.KEY.X" no encontrada`; `find ""` exit 2; `get ""` exit 1.
- **H. Streams:** `check` sin toml → D011 en stdout, stderr vacío, exit 1; consulta con error de parser → aviso exacto en stderr, JSON en stdout sin `aviso`, exit 0; usage/errores solo en stderr.
- **Args/root:** flags antes/después del posicional; `--root`/`--root=`; root repetido último gana; root symlink intermedio + final real aceptado; root con symlink final/`..`/barras/puntos rechazado.
- **I/J. CWD:** `cmd.Dir=<proyecto>` + `check` sin root → mismo resultado que `--root` absoluto desde cwd ajeno; `init` con `cmd.Dir=<temp>` crea `dicc.toml` allí; no contamina el repo.
- **K. End-to-end:** copia de `testdata/ok` → `index` 4/0, árbol igual a `expected/`, cache creado; `status` OPERATIVO; segundo index 0/4, árbol idéntico; segundo status cache fresco; keys/ls/find/get/path correctos.
- **L. Robustez:** binario renombrado `dicc-custom` y copiado/movido dan los mismos resultados; doble init/index estables; cache read-only y root read-only no rompen consultas; concurrencia básica de `status`/`index` sin crash.
- **M. Determinismo:** dos corridas con mismos args/root → mismo exit/stdout/stderr; dos copias de `testdata/ok` → misma salida.

## 5. Tests dejados en la copia

- `/tmp/dicc-contratest-f13/cmd/dicc/main_contratest_test.go` — 10 funciones `TestMainCT...`.
- Cubre build/install, binario movido/renombrado, sin args y flags inválidos, exit codes, init/check/index, status 1–7, consultas y streams, cwd/root, end-to-end, robustez y concurrencia.
- No hay tests fallando intencionalmente.
- No se modificó producción ni los tests existentes.

## 6. Addendum 13.1 (2026-12-03)

Aclaración de contexto: los bugs de I/O de `status` de la fase 12 quedaron corregidos en **12.1**
(`countMD` devuelve error y la comparación de generados distingue `IsNotExist` de otros errores de
`ReadFile`). El binario actual invoca ese `status` corregido, por lo que **no hereda** el
comportamiento antiguo descrito en el apartado “Contexto de bugs previos”. No hay cambios en
`main.go` ni en los tests de este contrattest; solo se aclara el estado histórico.
