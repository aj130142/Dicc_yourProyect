# Contratest adversarial — dicc v5, fase 10 (cache)

Copia de trabajo: `/tmp/dicc-contratest-f10` (repositorio original intacto salvo este informe).
Fecha: 2026-12-02. Entorno: Linux amd64, Go 1.27.4, uid 1000, umask 022.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f10 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f10
cd /tmp/dicc-contratest-f10
gofmt -l internal cmd
go build ./...
go vet ./...
go test ./... -count=1
go test ./... -count=2
go test ./internal/index -run 'TestCacheCT' -count=1 -v
```

- Tests de contratest: **20** funciones `TestCacheCT...` en `internal/index/cache_contratest_test.go`, **110** entradas `=== RUN` con subtests.
- Resultado: **20 pass, 0 fail, 0 skip**. `go test ./... -count=1` y `-count=2` verdes; `gofmt -l internal cmd` sin salida; `go build` y `go vet` verdes.
- **No se confirmó ningún bug en `cache.go`, `LoadCache`, `Lookup`, `Put`, `Prune`, `Save`, `Load`, `Check` ni en la CLI por la introducción de cache.**
- No se modificó producción. En la copia solo se agregó `internal/index/cache_contratest_test.go`. En el original solo se agregó este informe.
- `testdata/` quedó idéntico: hash SHA-256 del listado antes y después `26384f2037270a50a271fde10d6534df6067771838a534dba89b9f6e7ef54ab0`.
- `diff -rq` original vs copia (excluyendo `.git`, `doc`) solo muestra `internal/index/cache_contratest_test.go`.

## 2. Hallazgos por severidad

### Bugs confirmados en cache

**Ninguno.** No quedó ningún test fallando intencionalmente.

### Bugs heredados conocidos (fuera de alcance, no corregidos)

- **Fase 9.1, A1:** root symlink final con `link/`, `link/.`, `link//`, `link/./` se acepta y `init`/`check`/`index` escriben a través del symlink.
- **Fase 9.1, A2:** root `link/..` se acepta y escribe en el padre del destino.
- Están documentados en `doc/test/dicc-contratest/dicc-contratest-f9/CLI_9_1_CONTRATEST.md`. No se volvieron a probar ni se corrigieron en esta fase; la misión de la fase 10 es cache.

### Riesgos/limitaciones observadas (no confirmados como bugs)

Estos son comportamientos reales verificados. Coinciden con decisiones fijadas o con límites no definidos por la spec, por lo que se documentan como ambigüedades, no como bugs:

1. **Stat confía en `Size` + `MTime`:** con mismo tamaño y mtime forzado y contenido distinto, el cache devuelve `CacheFresh=true` y reutiliza el modelo viejo. Ver: `TestCacheCTPipelineEstados/mismo_size_mtime_falso_fresco`.
2. **Hash vacío con stat fresco:** si `Size`/`MTime` coinciden y `saved_at` es viejo, `Lookup` devuelve fresco sin llamar `read` aunque `Hash == ""`. Ver: `TestCacheCTLookup/hash_vacio_stat_fresco`.
3. **`saved_at` cero:** no invalida; hashea y acepta si el hash coincide. Ver: `TestCacheCTPipelineEstados/saved_at_cero`.
4. **`saved_at` futuro:** stat fresco sin `read`. Ver: `TestCacheCTRiesgosConocidos/saved_at_futuro_pipeline`.
5. **`saved_at = MinInt64`:** `SavedAt - 2s` desborda y la regla de stat puede dar fresco sin `read`. Ver: `TestCacheCTRiesgosConocidos/saved_at_min_int`.
6. **JSON top-level `null` / `{}` / sin `parser_version`:** no D110; se tratan como versión distinta (`present=true`, `fresh=false`), se reparsea y se reescribe con versión 1. Ver: `TestCacheCTRiesgosConocidos/top_level_null_y_vacio`.
7. **Symlink de `.dicc-cache`:** `LoadCache` lo sigue; `Save` escribe en el destino externo. Ver: `TestCacheCTRiesgosConocidos/symlink_cache_dir_save_fuera`.
8. **Symlink de `model.json`:** `LoadCache` lo sigue; `Save` reemplaza el symlink con un archivo regular y no toca el target externo. Ver: `TestCacheCTRiesgosConocidos/symlink_model_reemplazado`.
9. **`.dicc-cache` symlink a archivo:** D110. Ver: `TestCacheCTRiesgosConocidos/cache_dir_symlink_a_archivo`.
10. **`.dicc-cache` archivo / `model.json` directorio:** D110 y Save silencioso; sin temporales. Ver: `TestCacheCTLoadCacheEntradas` y `TestCacheCTSave`.
11. **Permisos:** `model.json` 000 y `.dicc-cache` 000 → D110; reconstrucción si el directorio lo permite. Ver: `TestCacheCTLoadCacheEntradas/model_json_sin_permiso`, `.../cache_dir_sin_permiso`.
12. **Directorio del cache con umask 077:** `MkdirAll(0755)` queda en 0700; el archivo sí queda 0644 por `Chmod` explícito. Ver: `TestCacheCTRiesgosConocidos/umask_077`.
13. **Save falla en silencio:** directorio read-only o target inválido; `Load`/`Check` no fallan y el comando sigue. Ver: `TestCacheCTSave/dir_readonly`, `.../model_directorio`, `.../cache_dir_archivo`, `TestCacheCTRiesgosConocidos/save_falla_primer_load`, `.../save_falla_con_cache`.
14. **Sin `fsync` ni locking:** el rename es atómico, pero no hay serialización entre procesos; la prueba de concurrencia básica no mostró corrupción ni panic. Ver: `TestCacheCTRobustez/concurrencia_basica`.
15. **D110 depende del error de `encoding/json`:** el fixture de archivo vacío produce `unexpected end of JSON input`; otros errores cambian el detalle.
16. **Cache con errores:** `index` con errores de validación puede crear `.dicc-cache/` pero no escribe `dicc/`. Ver: `TestCacheCTCLIIndexErroresCacheaSinDicc`.
17. **Proyecto vacío con cache válido:** `Load` reescribe el cache porque `cache.present=true`; sin cache y sin D110 no crea `.dicc-cache/`. Ver: `TestCacheCTPipelineEstados/vacio_con_cache`, `.../vacio_sin_cache`.

## 3. Casos verdes (evidencia A–R)

- **A. Sin cache:** primera `Load` → `present=false/fresh=false`, crea `model.json`; segunda → `true/true`; mismos diagnósticos y keys.
- **B. Cache corrupto vacío:** D110 exacto `.dicc-cache/model.json: warning D110: cache ilegible, se reconstruye: unexpected end of JSON input`; `present=false/fresh=false`; reconstruye; segunda sin D110.
- **C. Versión 999:** `present=true/fresh=false`, sin D110; reparsea; `parser_version` vuelve a 1.
- **D. Archivos:** agregar/quitar/renombrar → `fresh=false`; `Prune` elimina entradas ausentes.
- **E. Contenido:** cambio de contenido → `fresh=false` y `Project` refleja la desc nueva.
- **F. Mtime sin contenido:** `fresh=true`; sentinel en el `FileModel` cacheado aparece en `Project`, demostrando reutilización sin reparseo.
- **G. Lookup:** stat fresco sin `read`; borde exacto `MTime == saved_at-2s` hashea; hash igual actualiza `MTime`/`Size`; hash distinto, `read` error, `fi`/`read`/cache nil y entradas ausentes/nil → miss sin panic.
- **H. D005 cacheado:** dos `check` reportan D005; cache existe.
- **I. Asset borrado:** primera sin D010; se borra el asset sin tocar el `.go`; segunda con D010.
- **J. `--no-cache`:** `Load`/`Check`/CLI no leen ni escriben cache; `present/fresh=false`; cache corrupto preexistente intacto y sin D110.
- **K. Proyecto vacío:** sin cache y sin D110 no crea `.dicc-cache/`; `present/fresh=false`.
- **L. Fallo de Save:** directorio read-only y primer `Load` sin cache → resultados correctos, sin error, sin cache creado; con cache preexistente → cache intacto y `present/fresh=true`.
- **M. Invisibilidad:** `Check`/`Load` con cache vs `NoCache` → mismos diagnósticos, keys y `Generated`; `index` CLI con/sin cache → mismo stdout y mismo árbol `dicc/`.
- **N. Fixture D110:** `check` exacto con D110 + resumen, exit 0; segunda sin D110; `index` con D110 escribe `dicc/` y cache.
- **O. Formato:** `model.json` tiene exactamente `parser_version`, `saved_at`, `files`; versión 1; `saved_at > 0`; contiene `src/a.go` y `src/b.go`; cada FileModel incluye `Diagnostics`; sin `model-*.tmp`; dir 0755 y archivo 0644.
- **P. CLI:** `check`/`index` con cache no rompen salida ni exit; D110 es warning; index con errores cachea y no escribe `dicc/`; warnings D103/D104 escriben; `init` no toca cache.
- **Q. Ubicaciones inválidas:** `.dicc-cache` archivo, `model.json` directorio, symlinks a archivo, permisos → D110 o comportamiento documentado; Save silencioso; sin panic.
- **R. Robustez:** `files:null`, entrada nil, campos vacíos, hash vacío, rutas raras, cache con `Files` nil, `Put`/`Prune`/`Save` nil, concurrencia básica → sin panic; se reparsea/reconstruye cuando corresponde.

## 4. Tests dejados en la copia

- `/tmp/dicc-contratest-f10/internal/index/cache_contratest_test.go` — 20 funciones `TestCacheCT...`, 110 entradas con subtests, `package index_test`.
- Cubre `LoadCache`, `Lookup`, `Put`/`Prune`/`Save`, `Load`, `Check`, CLI `init`/`check`/`index`, invisibilidad, D110, D005/D018 cacheados, D010 con asset borrado, formato, ubicaciones inválidas, permisos y robustez.
- No hay tests fallando intencionalmente: no se confirmó ningún bug nuevo en cache.
- No se modificó producción ni los tests existentes del repositorio original.

## 6. Addendum 10.1 (2026-12-02)

Dos correcciones de registro/código posteriores al contrattest:

1. **A1/A2 de fase 9.1 ya estaban corregidos.** El apartado "Bugs heredados" de este informe
   afirmaba que seguían presentes, pero la fase 9.2 los corrigió en el repo actual:
   `internal/cli/cli.go` (`normalizeRoot`: rechaza `..` y symlink final) y
   `internal/index/scan.go` (`ScanFiles`: mismo criterio). Ver el addendum 9.2 de
   `doc/test/dicc-contratest/dicc-contratest-f9/CLI_9_1_CONTRATEST.md`. El resto de este informe
   queda como registro histórico de la fase 10.
2. **Riesgo #5 corregido:** `Lookup` ahora exige `SavedAt > 2s` y `MTime > 0` para el atajo por
   stat, evitando el desbordamiento con `SavedAt = MinInt64`. Tests nuevos:
   `TestLookupSavedAtInvalidos` y `TestCacheSavedAtMinIntReparsea`.
3. Los riesgos restantes (stat confía en size+mtime, hash vacío con stat, `saved_at` futuro,
   symlinks de `.dicc-cache`, umask, Save silencioso, sin locking, cache con errores, proyecto
   vacío) se mantienen como decisiones o limitaciones documentadas.

Gate repo: `gofmt -l internal cmd`, `go build`, `go vet` y `go test -count=1` limpios.
