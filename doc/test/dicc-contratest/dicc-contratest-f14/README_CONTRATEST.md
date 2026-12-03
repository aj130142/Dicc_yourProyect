# Contratest adversarial — dicc v5, fase 14 (README / contrato documental)

Copia de trabajo: `/tmp/dicc-contratest-f14` (repositorio original intacto salvo este informe).
Fecha: 2026-12-03. Entorno: Linux amd64, Go 1.27.4, uid 1000, umask 022.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest-f14 && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest-f14
cd /tmp/dicc-contratest-f14
gofmt -l internal cmd
go build ./...
go vet ./...
go test ./... -count=1
python3 cmd/docscheck/docscheck.py
```

Verificación adicional con el binario real:

```
go build -o /tmp/f14bin/dicc ./cmd/dicc
GOBIN=/tmp/f14gobin go install ./cmd/dicc
/tmp/f14bin/dicc ...        # flujo README, ejemplos, formatos, cache
```

- **No se confirmó ningún bug funcional ni documental de severidad alta/media.**
- Se encontraron **3 hallazgos bajos**, todos de forma o detalle; ninguno impide usar la CLI.
- El bloque “Instrucción para IA” es **idéntico byte a byte** a §10.5.
- Las tablas de diagnósticos tienen los códigos y cantidades correctos: 19 filas de error (D001–D018 + D011 A/B) y 12 warnings (D101–D112). D110 figura como warning.
- No se modificó README, producción ni tests. En la copia solo se agregó `cmd/docscheck/docscheck.py`. En el original solo se agregó este informe.
- `testdata/` quedó idéntico: hash SHA-256 del listado antes y después `e18f1b88a1f46b98a512a300b39f59825db77e54cb550c8274613e6c1b14b7e6`.
- Gates: `gofmt -l internal cmd`, `go build ./...`, `go vet ./...` y `go test ./... -count=1` verdes.

## 2. Checklist §15

| Ítem | Estado | Evidencia |
|---|---|---|
| Qué es y qué problema resuelve | ✅ | `## Problema que resuelve` |
| Instalación (`go install ./cmd/dicc`) | ✅ | `go install ./cmd/dicc`; binario instalado y ejecutado |
| Flujo de arranque | ✅ | init → keys --tree → editar → check → index → status ejecutado |
| Formato de `dicc.toml` con ejemplo | ⚠️ | Estructura correcta; el ejemplo usa `archivo = "hubBattle"` redundante (hallazgo B2) |
| Gramática de la key y directivas | ✅ | Regex, 64, reservados, directivas y repeatabilidad coinciden con §3 |
| Diagnósticos D001–D018 / D101–D112, D011 A/B | ⚠️ | Códigos/severidades correctos; mensajes usan otros placeholders (hallazgo B1) |
| Comandos de consulta con ejemplos y formatos | ⚠️ | Bloque de comandos idéntico a §9.1; formatos de status y detalles de escape/TOON insuficientes (hallazgo B3) |
| Sección “Instrucción para IA” | ✅ | Byte a byte igual a §10.5 |
| Nota `.dicc-cache/` / `.gitignore` | ✅ | Transparente, borrable, regenerable, `.gitignore` |
| Markdown válido | ✅ | Fences balanceados, tablas con header/separador, sin encabezados duplicados |

## 3. Hallazgos por severidad

### Bajo — B1. Los mensajes de diagnósticos usan nombres de placeholder distintos de §5.2/§5.3

- **Spec:** §5.2/§5.3 definen las plantillas con `<key>`, `<keyPadre>`, etc.
- **README:** líneas 103–105, 110 y 121–122, 127.
- **Diferencias:**
  - D007: spec `key "<key>" duplicada…`; README `key "<id>" duplicada…`.
  - D008: spec `key "<key>" sin dicc:desc`; README `key "<id>"…`.
  - D009: spec `dependencia "<key>" de "<keyPadre>"…`; README `dependencia "<dep>" de "<key>"…`.
  - D013: spec `key "<key>" fuera…`; README `key "<id>"…`.
  - D101/D102/D107: spec usa `<key>`; README usa `<id>`.
- **Impacto:** semántico nulo; los valores emitidos son los mismos. Es una divergencia literal/documental.
- **Repro:** `python3 cmd/docscheck/docscheck.py` (imprime los pares esperado/real).
- **Fix sugerido:** alinear los placeholders a §5.2/§5.3 o indicar explícitamente que los nombres de variable son ilustrativos.
- **Severidad:** Bajo.

### Bajo / ambigüedad — B2. El ejemplo de `dicc.toml` usa un `archivo` redundante

- **Spec/decisión:** §4.1 dice que `archivo` igual al nombre del concepto → D109 (`archivo "<nombre>" redundante en concepto "<id>"`). El propio README lista D109 y el ejemplo lo viola.
- **README:** `## Formato de dicc.toml`, `[CLI.menu.hubBattle]` con `archivo = "hubBattle"`.
- **Real reproducido con el binario:** temp con el TOML del README + key `CLI.menu.hubBattle.start`:
  ```
  dicc.toml: warning D109: archivo "hubBattle" redundante en concepto "CLI.menu.hubBattle"
  0 errores, 1 warnings
  ```
  exit 0; `index`/`status` repiten el warning.
- **Nota:** la spec §4.1 tiene el mismo ejemplo, por lo que también puede treatse como ambigüedad heredada.
- **Fix sugerido:** cambiar a `archivo = "batalla"` (o quitar `archivo`) para que el ejemplo sea limpio.
- **Severidad:** Bajo (ejemplo, no comando).

### Bajo — B3. Formatos con detalle documental insuficiente

- **Status:** el README enumera los siete estados y dice “Plain y JSON”, pero no muestra el objeto JSON (9 campos) ni el layout completo/marcadores/sugerencias de §9.6/§10.2. El ejemplo `dicc status | tail -3` sí coincide con la salida real:
  ```
  Validación:             0 errores, 0 warnings

  Estado: OPERATIVO
  ```
- **TOON:** el header y la fila son coherentes, pero no se documentan las reglas de quoting/escape de §10.3 ni que `estado` vacío termina en coma.
- **ls/find plain:** no se documenta el escape de `\`, `"` y tab en `desc`, ni que un estado vacío deja el tab final (§10.1).
- **get --json:** se dice “mismos campos”, pero no se enumeran los campos concretos ni `omitempty`.
- **Impacto:** omisiones; no hay ninguna afirmación falsa.
- **Repro:** comparar `## Ejemplos de consulta`, `### ls / find` y `### keys / status` con §10/§9.6.
- **Fix sugerido:** agregar los detalles anteriores; no es obligatorio para el funcionamiento.
- **Severidad:** Bajo.

## 4. Ambigüedades (no bugs)

1. Las claves `CLI.menu.hubBattle.start` y las salidas del ejemplo son ilustrativas; no existen en fixtures. La gramática es válida y los comandos/flags son correctos.
2. El ejemplo de `dicc.toml` con `archivo = "hubBattle"` hereda una inconsistencia presente en el propio ejemplo de §4.1; por eso B2 también puede considerarse ambigüedad.
3. No hay tests automatizados del README; la verificación es documental/script.
4. `issues.md` [11.1] no aparece en el README; la decisión fijada indica que no es obligatorio.
5. El README puede omitir detalles internos (JSON de cache, campos no expuestos); no es un fallo.
6. `go install` requiere raíz del módulo y GOBIN/PATH válidos.
7. El README no promete `--version`, `fix`, `watch`, `server` ni `web/`.

## 5. Casos verdes y evidencia

- **Bloque IA:** `docscheck.py` reporta `IA: identico byte a byte`.
- **Comandos:** el bloque de sintaxis del README es igual al de §9.1; las sintaxis documentadas se ejecutaron contra el binario con exit 0:
  `init`, `check --no-cache`, `index --no-cache`, `ls --json/--toon/--plain`, `find ALFA --json/--toon/--plain`, `get ... --json/--plain`, `path ...`, `keys --tree/--json`, `status --json`.
- **Combinaciones inválidas no sugeridas:** `check --json`, `keys --plain`, `path --json`, `status --plain`, `ls --tree`, `ls --no-cache` → exit 2, stdout vacío, stderr no vacío.
- **Init/flujo:** init crea esqueleto y es idempotente; check/index/status funcionan; `dicc.toml` del README produce D109 solo por `archivo` redundante.
- **Formatos:** tree con dos espacios por nivel y dos antes de `file:line`; `find` con tabs; TOON header/fila de 5 campos; `status | tail -3` coincide; `ls --json` vacío devuelve `[]`; `keys` vacío deja stdout vacío y stderr exacto.
- **Cache:** `index` con y sin cache produjo el mismo hash de árbol (`d73c2768aaedd9647c8eb8189483c714399032fbf21fb23634159c9d2f417b2b`); tras borrar `.dicc-cache/` y reindexar, el hash fue el mismo.
- **Markdown:** 24 fences balanceados; 3 tablas bien formadas; sin encabezados duplicados; HTML detectado solo como placeholders dentro de código.
- **Gates:** `gofmt -l internal cmd`, `go build ./...`, `go vet ./...`, `go test ./... -count=1` verdes.
- **No contaminación:** `testdata/` sin cambios; diff original/copia solo muestra `cmd/docscheck/` en la copia; original solo recibe este informe.

## 6. Scripts dejados en la copia

- `/tmp/dicc-contratest-f14/cmd/docscheck/docscheck.py` — extrae bloques y tablas, compara el bloque IA, cuenta/verifica diagnósticos, compara el bloque de comandos con §9.1, valida fences/tablas/headings y revisa ejemplos TOON/tree/TOML/gramática.
- No se modificó README ni producción.

## 7. Addendum 14.1 (2026-12-03)

Los tres hallazgos bajos quedaron corregidos en `README.md`:

- **B1:** placeholders alineados a §5.2/§5.3 (`D007`, `D008`, `D009`, `D013`, `D101`, `D102`,
  `D107`; los de conceptos D104/D108/D109/D111 siguen como `<id>`).
- **B2:** el ejemplo de `dicc.toml` ahora usa `archivo = "batalla"`; verificado con el binario:
  `0 errores, 0 warnings` e `index` correcto (sin D109).
- **B3:** se documentaron escapes de plain en ls/find, quoting de TOON y coma final con estado
  vacío, campos/omitempty de `get --json`, layout/sugerencias de status y su JSON de 9 campos con
  `validacion:null` en estados 1–2.

Bloque IA sigue idéntico byte a byte; tablas 19 filas de error (D011 A/B) + 12 warnings; gate
verde. Las ambigüedades restantes del informe no cambian.
