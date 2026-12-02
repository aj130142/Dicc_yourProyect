# Contratest adversarial — dicc v5, fase 8 (pipeline + arnés)

Copia de trabajo: `/tmp/dicc-contratest-f8` (repositorio original intacto salvo este informe).
Fecha: 2026-12-01.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f8 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f8
cd /tmp/dicc-contratest-f8
go build ./... && go vet ./... && go test ./...     # gate base: ok
go test ./internal/index -run 'TestPipeCT' -v        # contratest
go test ./... -skip 'TestPipeCT_BugD016PrimeraGenerada'
gofmt -l internal cmd                                # sin salida
```

- Tests de contratest: **20** funciones en `internal/index/pipeline_contratest_test.go`, **61** entradas `=== RUN` con subtests.
- **0 tests fallan.** Gate completo `ok dicc/internal/index`; `go vet` limpio; `gofmt -l internal cmd` sin salida.
- No se modificó producción; solo se agregó `pipeline_contratest_test.go` en la copia.
- **No se encontró ningún bug confirmado en Load/Check ni en el arnés.** El bug D016 de primera generación detectado en la fase 7 ya está corregido en esta copia: la regresión `TestPipeCT_BugD016PrimeraGenerada` pasa.
- **1 ambigüedad relevante:** D012 de sintaxis/taxonomía vacía con claves también emite D011-B con mensaje “dicc.toml está vacío”.

## 2. Hallazgos por severidad

### Crítico / Alto / Medio / Bajo

**No se confirmaron bugs.**

### Sonda que quedó como ambigüedad (no bug)

- **D012 + D011-B:** con `dicc.toml = "[A"` y una clave, `Check` devuelve:
  - `dicc.toml: error D011: dicc.toml está vacío y el código tiene 1 claves`
  - `dicc.toml: error D012: dicc.toml inválido: toml: line 0: expected '.' or ']' to end table name, but got '\x00' instead`
  `LoadTaxonomy` devuelve una taxonomía vacía + D012; `Validate` ve `Empty()` y claves, y aplica la regla de §6.2. Coincide con la letra de §6.2 y con la decisión de D011-B, pero el mensaje “está vacío” es engañoso para un archivo con contenido. **Ambigüedad de spec, no bug.**

## 3. Ambigüedades de la spec (no bugs confirmados)

1. **D012 syntax/taxonomía vacía + claves → D011-B** (arriba). El arnés D012 no tiene claves, por lo que no la dispara.
2. **Check corre todas las etapas aunque haya errores:** D011-A/D011-B pueden acompañarse de D010 y D103; D011-A/B suprimen D013/D104. Verificado.
3. **Load ordena diagnósticos** (decisión propia; la spec solo exige orden en Check).
4. **Paso 8 sin cache:** `NoCache` se acepta pero no se usa; `CachePresent/CacheFresh=false`; `.dicc-cache` corrupto/preexistente no produce D110 ni error y no se modifica.
5. **D110 diferido:** no hay carpeta D110 ni diagnóstico; el arnés tiene 28 carpetas y D111/D112 por código.
6. **Root vacío `""`** → error de `ScanFiles`; root inexistente/archivo → error.
7. **FindOrphans con `dicc` symlink a directorio:** `os.Stat` lo ve directorio, `WalkDir` no sigue el symlink raíz → sin huérfanos. Coincide con “no seguir symlinks de directorio”.
8. **`dicc/` archivo** → nil; `.MD` ignorado; `.md` case-sensitive; symlinks `.md` tratados como archivo.
9. **`expected.txt` sin pistas ni resumen**; `gofmt -l .` no es el gate (D018 inválido a propósito); el gate válido es `gofmt -l internal cmd`.
10. **D111/D112 viven en tests de código**, no en carpetas.
11. **Keys/vars nil no son inyectables** por Load/Check; se verificó la robustez equivalente en `Load` con `FileModel.Diagnostics` preexistentes.

## 4. Casos que pasaron (evidencia)

- **A Load básico:** key presente; D009 de Aggregate + D014 de parser ordenados; `FileModel.Diagnostics` intactos; flags de cache false.
- **B sin dicc.toml + key:** exactamente D011-A, sin D013; `Generated` vacío no nil; sin `.dicc-cache`.
- **C dicc.toml vacío + key:** exactamente D011-B con `1 claves`; sin D013/D104.
- **D sin dicc.toml y sin claves:** D011-A; sin D013/D104; `Generated` vacío; sin `.dicc-cache`.
- **E combinado:** D010 + D013 (orden por código), sin D104/D016.
- **F arnés:** exactamente 28 carpetas, sin D110/D111/D112; cada fixture copiado a temp da `expected.txt` byte a byte con `NoCache:true` y con `Options{}`; `testdata/errores` no se modifica.
- **G D111/D112 construidos:** solo D111 exacto (`dicc.toml:0`) y solo D112 con File de ruta, severity y mensaje.
- **H no escritura:** Check con `NoCache:true` y `Options{}` no crea/modifica `dicc/` ni `.dicc-cache`; snapshot idéntico.
- **I errores + Project/FindOrphans:** D016 (error) y D013? no; D016 + D103 (warning) ordenados; `Generated` con la ruta colisionada.
- **J I/O:** root inexistente/archivo/vacío → error; `dicc.toml` directorio → error; `.go` y `dicc.toml` sin permisos → error (skip si euid 0).
- **K orden:** D010, D013, D016 (errores) y D103 (warning) en ese orden.
- **L determinismo:** dos Check y dos Load con diagnósticos y `Generated`/`Project.Keys` idénticos.
- **M robustez:** root vacío; sin `.go`; `FileModel.Diagnostics` preexistente (D014) intacto en Load y Check; sin panic.
- **Extras:** D011-A/B con D010/D103 y supresión de D013/D104; D106 solo Aggregate; D108/D109 solo taxonomía; cache corrupto sin D110; `dicc` symlink a directorio; `.MD` ignorado.

## 5. Tests dejados en la copia

- `/tmp/dicc-contratest-f8/internal/index/pipeline_contratest_test.go` — matriz A–M, arnés 28, extras, sondas D012/D016 y regresión del D016 de fase 7.
- No hay tests fallando intencionadamente: no se confirmó ningún bug nuevo.
