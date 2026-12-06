# Plan de ejecución — mejoras de dicc (sin explorador visual)

Fecha: 2026-12-05  
Estado: propuesto  
Audiencia: otra IA o desarrollador que implemente los cambios  
Alcance: mejoras 1–7 de la revisión del proyecto. El explorador visual queda documentado aparte y **fuera de alcance**.

## 1. Objetivo

Mejorar confiabilidad de entrega, consumo de memoria, pequeños errores de render y experiencia de uso del CLI sin cambiar el comportamiento salvo donde una tarea lo indique.

## 2. Reglas de trabajo

- Trabajar sobre el working tree actual; antes de editar revisar `git status` y `git diff`.
- Hay optimizaciones sin commit en `internal/index/`. **No hacer reset, checkout ni reescribir ese trabajo.**
- No hacer commits, tags ni releases salvo que el usuario lo pida explícitamente.
- No agregar dependencias para estas tareas.
- No cambiar el contenido de las fichas, los diagnósticos, el orden ni los exit codes, excepto en los puntos donde la tarea agrega una salida nueva.
- No actualizar goldens con `-update` de forma global. Revisar cada diferencia intencional.
- Mantener D103 y el formato `model.json` actual (`cacheParserVersion = 2`).
- Fuera de alcance: watch, server, web/app visual, auto-fix, borrado de huérfanos, transacción completa de `dicc/`, locks de cache y soporte de otros lenguajes.

## 3. Verificación de base

Ejecutar antes de empezar y guardar el resultado como referencia:

```sh
gofmt -l cmd internal
go vet ./...
go test ./... -count=1
go test -race ./... -count=1
go test -tags limits ./... -count=1
```

Benchmark de referencia para las tareas de performance:

```sh
go test -tags limits -run '^$' -bench 'Benchmark(Check|Aggregate)' \
  -benchmem -benchtime=3x ./internal/index

DICC_BENCH_VOLUME=100k go test -tags limits -run '^$' \
  -bench 'BenchmarkCheck/100k$' -benchmem -benchtime=1x ./internal/index
```

`B/op` mide bytes asignados, no memoria residente. No presentarlo como consumo RAM máximo.

## P1 — CI para push y pull requests

**Prioridad:** alta.

**Archivos:**

- nuevo `.github/workflows/ci.yml`;
- conservar `.github/workflows/release.yml` para releases.

**Cambios:**

1. Ejecutar el workflow en `push` y `pull_request`.
2. Usar `go-version-file: go.mod`.
3. En Linux ejecutar:

   ```sh
   test -z "$(gofmt -l cmd internal)"
   go vet ./...
   go test ./... -count=1
   go test -race ./... -count=1
   go test -tags limits ./... -count=1
   ```

4. Ejecutar al menos build y tests normales también en Windows. Los tests de fallos POSIX ya tienen build tags adecuados; no forzarlos en Windows.
5. No agregar lintters, servicios ni actions de terceros innecesarias.

**Aceptación:**

- Un PR ejecuta todos los checks anteriores.
- El release sigue compilando los seis binarios actuales.
- Un error de formato, vet, test o race bloquea CI.

## P2 — Saltar el análisis de ciclos cuando no hay dependencias

**Archivos:**

- `internal/index/aggregate.go`;
- `internal/index/aggregate_test.go`;
- `internal/index/limits_bench_test.go` si se agrega benchmark específico.

**Problema:** `nontrivialComponents` se ejecuta para todas las keys aunque `adj` no tenga aristas. En el benchmark de 100k keys sin deps asignó aproximadamente 34,7 MB.

**Cambio mínimo:**

1. Al construir `adj`, contar las aristas después de deduplicar dependencias.
2. Si el total es cero, no llamar a `nontrivialComponents`.
3. Mantener el camino actual cuando haya una o más aristas, incluida una auto-dependencia.

**Tests:**

- Muchas keys sin `deps`: mismo resultado y ningún D106.
- Auto-dependencia `A → A`: sigue saliendo D106.
- Ciclos simples y múltiples: mismos mensajes, archivos y líneas que antes.

**Aceptación:**

- Diagnósticos idénticos en toda la suite.
- Menos `B/op` en `Aggregate` sin deps; registrar antes/después.
- No cambiar la implementación de Tarjan en esta tarea.

## P3 — Escapar correctamente backslash y pipe en tablas Markdown

**Archivos:**

- `internal/index/project.go`, `escaparCelda`;
- `internal/index/project_test.go`.

**Problema:** actualmente solo se escapa `|`. Una entrada `\|` puede terminar como `\\|` y romper la columna.

**Cambio mínimo:**

- Escapar `\` antes que `|`, usando un único replacer o dos reemplazos en ese orden.

**Tests:**

- Nombre/desc con backslash simple, pipe y combinación backslash+pipe.
- Mantener los casos actuales `v|1` y `desc | pipe` sin cambios.

**Aceptación:** el Markdown esperado conserva el contenido y no introduce columnas adicionales.

## P4 — `help` y `version`

**Archivos:**

- `internal/cli/cli.go`;
- `cmd/dicc/main.go` y `cmd/dicc/main_test.go`;
- `.github/workflows/release.yml` si se inyecta la versión;
- `README.md`;
- golden/CLI tests afectados.

**Cambios mínimos:**

1. `dicc help`, `dicc -h` y `dicc --help` imprimen la ayuda actual y devuelven 0.
2. Los comandos desconocidos siguen devolviendo 2 con el mismo mensaje.
3. `dicc version` y `dicc --version` imprimen una versión no vacía.
4. Para binarios release, inyectar el tag con una variable string de `package main`, por ejemplo `-X main.version=$GITHUB_REF_NAME`. En desarrollo puede imprimir `dev` o la versión de `runtime/debug.ReadBuildInfo` si está disponible.
5. Documentar ambos comandos en README y en `usage`.

**Tests:**

- help en sus tres formas: exit 0, ayuda en stdout y stderr vacío;
- versión no vacía en desarrollo;
- flag `version` en posición inválida o con argumentos inesperados: error de uso consistente;
- release conserva la inyección de versión en los seis binarios.

**Aceptación:** no cambia ninguna otra salida.

## P5 — Reducir allocations del render de Markdown

**Archivos:**

- `internal/index/project.go`;
- tests de `Project`;
- `internal/index/limits_bench_test.go`.

Hacer dos cambios pequeños y medirlos por separado. Si uno no mejora el benchmark, revertirlo y conservar solo el útil.

### P5.1 Evitar renderizar `unico` cuando la partición ya está decidida

Hoy se renderiza `unico` antes de saber si `len(keys) > max_fichas` obliga a partir.

Cambio:

- Si `len(keys) > max_fichas && todasCincoOMas(keys)`, partir directamente sin construir `unico`.
- Si la partición depende de `max_lineas`, mantener el render necesario para contar líneas.
- Si no hay segmento para partir, conservar D111 y el archivo único exactamente como antes.
- Extraer una pequeña función/clausura de partición solo si evita duplicar el bloque; no crear una capa nueva.

### P5.2 Reservar capacidad del builder

En `renderKeys`, llamar a `b.Grow` con una estimación simple basada en la cantidad de keys y el texto que se va a escribir.

Reglas:

- No recorrer el AST ni leer archivos otra vez.
- No hacer una segunda renderización.
- Evitar una estimación que multiplique memoria sin límite para entradas hostiles.
- El contenido final debe quedar byte a byte idéntico.

**Benchmark/aceptación:**

```sh
DICC_BENCH_VOLUME=100k go test -tags limits -run '^$' \
  -bench 'BenchmarkCheck/100k$' -benchmem -benchtime=1x ./internal/index
```

- Sin diferencias en `Generated`, goldens ni diagnósticos.
- Registrar `ns/op`, `B/op` y `allocs/op` antes/después de cada sub-tarea.
- No afirmar mejora de memoria residente sin medirla aparte.

## P6 — `find --limit N` opcional

**Archivos:**

- `internal/cli/cli.go` (opciones y parser de flags);
- `internal/cli/find.go`;
- `internal/index/query.go` solo si hace falta un helper;
- tests de flags/consulta;
- `README.md`.

**Contrato:**

- Sin `--limit`, la salida actual queda idéntica.
- `--limit N` solo es válido para `find` y exige entero positivo.
- Aplicar el límite después del orden actual y antes de formatear.
- Si hay truncamiento, informar en stderr: `mostrando N de M coincidencias`.
- JSON/TOON/plain contienen solo los elementos mostrados.
- `--limit 0`, negativos, valores no numéricos o uso en otro comando: exit 2 con mensaje claro.

**Tests:**

- sin límite en los tres formatos;
- límite menor, igual y mayor que el total;
- texto de truncamiento en stderr;
- flags inválidos y combinación con `--json`, `--plain`, `--toon` y `--root`.

**Aceptación:** no cambia el orden ni el contenido de cada resultado.

## P7 — Instalación remota con `go install` (fase separada y condicional)

Ejecutar **solo si se confirma que dicc debe soportar instalación desde GitHub**. Hacerlo en un cambio separado de P1–P6 para poder revertirlo sin mezclar funcionalidad.

**Archivos:**

- `go.mod`;
- imports `dicc/internal/...` en `cmd/` e `internal/`;
- `README.md`;
- tests o strings que referencien el módulo.

**Cambios:**

1. Usar como ruta de módulo `github.com/aj130142/Dicc_yourProyect`.
2. Actualizar todos los imports a `github.com/aj130142/Dicc_yourProyect/internal/...`.
3. Ejecutar `go mod tidy`; no agregar dependencias nuevas.
4. Actualizar README con el comando real de instalación remota.
5. Verificar que la inyección de versión de P4 siga funcionando con `-X main.version=...`.

**Aceptación local:**

```sh
go build ./...
go test ./... -count=1
go install ./cmd/dicc
```

La prueba `go install github.com/aj130142/Dicc_yourProyect/cmd/dicc@latest` solo se puede validar después de publicar el módulo en el remoto.

## 4. Orden de ejecución recomendado

1. P1 CI: evita que los siguientes cambios se entreguen rotos.
2. P2 grafo sin deps: pequeño, medible y sin cambio de contrato.
3. P3 escape Markdown: bug chico y aislado.
4. P4 help/version: mejora de UX con tests de contrato.
5. P5 render: medir cada cambio por separado.
6. P6 `find --limit`: funcionalidad opt-in sin romper compatibilidad.
7. P7 módulo canónico: cambio separado y solo tras confirmación.

Cada fase debe quedar compilando y con tests verdes antes de pasar a la siguiente.

## 5. Verificación final global

```sh
gofmt -l cmd internal
go vet ./...
go test ./... -count=1
go test -race ./... -count=1
go test -tags limits ./... -count=1
go build ./...
```

Además:

- comparar los goldens y explicar cualquier cambio intencional;
- confirmar `dicc check` y `dicc index` en un proyecto real;
- comprobar que `index` con/sin cache produce archivos idénticos;
- documentar benchmarks antes/después de P2 y P5;
- dejar `git status` y `git diff` disponibles para revisión del usuario.

## 6. Riesgos a vigilar

- **CI multiplataforma:** no convertir diferencias de filesystem en cambios de comportamiento apresurados; primero analizar el fallo.
- **D106:** una auto-dependencia también cuenta como arista y no puede quedar omitida por el fast path.
- **Render:** cualquier diferencia byte a byte indica un cambio incorrecto, aunque el Markdown “se vea igual”.
- **Versión:** si se cambia la ruta del módulo en P7, probar de nuevo la inyección de versión del release.
- **`--limit`:** no cambiar salida por defecto ni el contrato de errores de otros comandos.

## 7. Entregables esperados

- Cambios de código y tests por fase.
- Workflow de CI funcional.
- README actualizado solo para los comandos/instalación que cambien.
- Resultados de benchmarks antes/después para P2 y P5.
- Un resumen final de archivos modificados, comandos ejecutados y cualquier diferencia de salida aprobada.
