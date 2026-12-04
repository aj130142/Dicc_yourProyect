# dicc 1.0

`dicc` es una CLI en Go que extrae un **diccionario de términos** desde directivas
`//dicc:*` en el código, lo valida contra una taxonomía declarada en `dicc.toml`, genera
markdown en `dicc/` para humanos y responde consultas puntuales para IA y diagnóstico.

## Problema que resuelve

El significado de los términos del dominio queda disperso en conversaciones, documentos y
código. `dicc` mantiene ese vocabulario cerca del símbolo al que pertenece y genera una vista
navegable sin que la IA tenga que cargar todo el diccionario en contexto.

## Instalación

### Binario precompilado

Descarga el binario para tu sistema desde
[Releases](https://github.com/aj130142/Dicc_yourProyect/releases/latest):

| Sistema | Archivo |
|---|---|
| Linux x86_64 / ARM64 | `dicc_linux_amd64` / `dicc_linux_arm64` |
| macOS Intel / Apple Silicon | `dicc_darwin_amd64` / `dicc_darwin_arm64` |
| Windows x86_64 / ARM64 | `dicc_windows_amd64.exe` / `dicc_windows_arm64.exe` |

Ejemplo en Linux o macOS:

```bash
curl -fsSL https://github.com/aj130142/Dicc_yourProyect/releases/latest/download/dicc_linux_amd64 \
  -o dicc && chmod +x dicc && sudo mv dicc /usr/local/bin/
```

### Desde el código

```bash
go install ./cmd/dicc
```

Requisitos: Go 1.22 o superior. Solo dependencia externa: parser TOML.

## Flujo de arranque

```bash
dicc init                 # crea dicc.toml si no existe
dicc keys --tree          # muestra la taxonomía implícita del código
# editar dicc.toml con las claves y sus desc
dicc check                # valida el proyecto
dicc index                # genera dicc/
dicc status               # estado del proyecto
```

## Formato de `dicc.toml`

Tres niveles: dominio → subdominio → concepto.

```toml
[CLI]
desc = "Interfaz de línea de comandos"

[CLI.menu]
desc = "Pantallas de menú"

[CLI.menu.hubBattle]
desc = "Menú principal de batalla"
archivo    = "batalla"     # opcional: nombre de archivo generado; no debe ser igual al concepto (D109)
max_fichas = 30            # opcional (default 50)
max_lineas = 500           # opcional (default 800)
```

- Dominio y subdominio solo aceptan `desc`.
- El concepto acepta `desc`, `archivo`, `max_fichas`, `max_lineas`.
- Un cuarto nivel, campos desconocidos o tipos incorrectos son inválidos.
- `Empty()` es true si no hay conceptos.

## Gramática de la key

`<seg>.<seg>.<seg>.<seg>[.<seg>...]`: mínimo 4 segmentos separados por `.`.

Cada segmento cumple `^[A-Za-z][A-Za-z0-9_-]*$`, máximo 64 caracteres, y no puede ser un
nombre reservado de Windows (`CON`, `PRN`, `AUX`, `NUL`, `COM1`–`COM9`, `LPT1`–`LPT9`,
case-insensitive). Los segmentos se copian literalmente a la ruta generada.

## Directivas

| Directiva | Argumentos | Efecto |
|---|---|---|
| `//dicc:key <KeyID>` | ID | abre la ficha (una por grupo) |
| `//dicc:desc <texto>` | texto, puede ser vacío | `Desc` |
| `//dicc:var [<KeyID>] <nombre> [<texto>]` | ver abajo | variable de la key |
| `//dicc:estado <valor>` | valor | `Estado`; válidos: `pendiente`, `en_progreso`, `hecho`, `deprecado` |
| `//dicc:nota <texto>` | texto | agrega nota (repetible) |
| `//dicc:deps <A>, <B>, …` | IDs separados por coma | dependencias (repetible) |
| `//dicc:fase <texto>` | texto libre | `Fase` |
| `//dicc:asset <ruta>` | ruta relativa al `.go` | asset (repetible) |

- `var` con primer token con `.` usa esa KeyID explícita; si no, usa la key del grupo o la
  key contenedora.
- Las rutas de `asset` se resuelven relativas al archivo `.go`.
- Una key inválida descarta su grupo.

Ejemplo:

```go
//dicc:key DOM.SUB.CORE.ALFA
//dicc:desc Descripción suficientemente larga
//dicc:estado hecho
//dicc:var v Descripción de la variable
func ALFA() {}
```

## Diagnósticos

Errores:

| Código | Condición | Mensaje |
|---|---|---|
| D001 | Segmento vacío, inválido o reservado | `segmento inválido "<seg>" en key "<key>"` |
| D002 | Menos de 4 segmentos | `key "<key>" tiene <n> segmentos, mínimo 4` |
| D003 | Segmento >64 | `segmento "<seg>" excede 64 caracteres` |
| D004 | Directiva desconocida | `directiva desconocida "<nombre>"` |
| D005 | Falta argumento | `directiva "<nombre>" requiere argumento` |
| D006 | `key`/`var` sin símbolo Go | `directiva "<nombre>" sin símbolo Go asociado en la línea siguiente` |
| D007 | Key duplicada | `key "<key>" duplicada (ya declarada en <archivo>:<línea>)` |
| D008 | Key sin desc | `key "<key>" sin dicc:desc` |
| D009 | Dependencia inexistente | `dependencia "<key>" de "<keyPadre>" no existe` |
| D010 | Asset inexistente | `asset "<ruta>" no existe en disco` |
| D011 A | Sin `dicc.toml` | `dicc.toml no encontrado` |
| D011 B | Taxonomía vacía con claves | `dicc.toml está vacío y el código tiene <N> claves` |
| D012 | `dicc.toml` inválido | `dicc.toml inválido: <detalle>` |
| D013 | Key fuera de taxonomía | `key "<key>" fuera de taxonomía: <detalle> no declarado` |
| D014 | Bloque sin `key` | `directiva "<nombre>" fuera de un bloque dicc:key` |
| D015 | Directiva repetida | `directiva "<nombre>" repetida` |
| D016 | Colisión de rutas | `ruta "<ruta>" colisiona con "<otra>"` |
| D017 | Var a key inexistente | `var "<nombre>" referencia key inexistente "<key>"` |
| D018 | Go no parseable | `archivo Go no parseable: <detalle>` |

Warnings:

| Código | Condición | Mensaje |
|---|---|---|
| D101 | `desc` vacía | `dicc:desc vacía en key "<key>"` |
| D102 | `desc` corta (<10 runas) | `dicc:desc muy corta en key "<key>" (<n> caracteres)` |
| D103 | Ficha autogenerada que `index` ya no generaría | `archivo huérfano "<ruta>" en dicc/` |
| D104 | Concepto sin claves | `concepto "<id>" declarado sin claves` |
| D105 | Asset sin embed | `asset "<ruta>" sin //go:embed en <archivo>` |
| D106 | Ciclo de deps | `ciclo de dependencias: <A> → <B> → <A>` |
| D107 | Estado inválido | `estado "<valor>" no reconocido en key "<key>"` |
| D108 | Concepto sin desc | `concepto "<id>" sin desc en dicc.toml` |
| D109 | `archivo` redundante | `archivo "<nombre>" redundante en concepto "<id>"` |
| D110 | Cache ilegible | `cache ilegible, se reconstruye: <detalle>` |
| D111 | Excede umbral sin segmento para partir | `concepto "<id>" supera umbral y no tiene segmento para partir` |
| D112 | Ruta >200 caracteres | `ruta "<ruta>" excede 200 caracteres` |

D103 solo aplica a fichas que llevan el marcador `<!-- autogenerado por dicc; no editar a mano -->`;
los `.md` escritos a mano dentro de `dicc/` se ignoran.

`check` imprime `<archivo>[:<línea>]: <severidad> <código>: <mensaje>`, las pistas de D011
indentadas dos espacios y el resumen `<e> errores, <w> warnings`. El `<archivo>` escapa `\`,
  tab, newline y CR; los newline/CR que aparezcan dentro del mensaje también se escapan por
  separado (CRLF → `\r\n`) para mantener una línea por diagnóstico.

## Comandos

```text
dicc init   [--root <dir>]
dicc check  [--no-cache] [--root <dir>]
dicc index  [--no-cache] [--root <dir>]
dicc ls     [--json|--toon|--plain] [--root <dir>]
dicc find   <texto> [--json|--toon|--plain] [--root <dir>]
dicc get    <key>   [--json|--plain] [--root <dir>]
dicc path   <key>   [--root <dir>]
dicc keys   [--tree] [--json] [--root <dir>]
dicc status [--json] [--root <dir>]
```

- `--root` default `.`; acepta `--root <dir>` y `--root=<dir>`; flags antes o después de
  posicionales; el comando va primero.
- Exit codes: `0` éxito; `1` resultado negativo (errores de validación, key inexistente,
  `status` sin configurar/con errores); `2` uso incorrecto, root inválido o error de I/O.
- Default de formatos: plain. `--plain` explícito solo aplica a `ls`, `find` y `get`;
  `keys` usa `--json`/`--tree`; `status` usa `--json`; `path` no tiene formatos.

### `ls` / `find`

Plain:
- `ls`: `<ID>\t<file>:<line>\t"<desc>"\t<estado>`
- `find`: `<ID>\t<file>:<line>\t"<desc>"`
- En el campo `<file>` se escapan `\`→`\\`, tab→`\t`, newline→`\n` y CR→`\r`; un CRLF se
  preserva como `\r\n`.
- En la descripción entre comillas se escapan `\`→`\\`, `"`→`\"`, tab→`\t`, newline→`\n` y
  CR→`\r`; un CRLF se preserva como `\r\n`. Un `estado` vacío en `ls` deja el tabulador final.

JSON: array de `{"id","file","line","desc","estado"}` (`estado` omitido si vacío). Sin
resultados: `[]`.

TOON (solo `ls`/`find`):

```text
keys[N]{id,file,line,desc,estado}:
  <id>,<file>,<line>,"<desc>",<estado>
```

- `id`, `file` y `estado` van sin comillas solo si todos sus caracteres están en
  `A-Za-z0-9_-./`; si no, se citan con `"..."`.
- `desc` va siempre entre comillas; escapes `\`, `"`, tab, newline y CR, con CRLF preservado
  como `\r\n`. En `file` se escapan `\`, tab, newline y CR, con CRLF preservado como `\r\n`;
  si tiene caracteres especiales, el campo va entre comillas.
- Un `estado` vacío es campo vacío y la fila termina en coma.

### `get` / `path`

`path`: `<file>:<line>`. El campo `<file>` usa los mismos escapes que `ls`/`find`.

`get --plain`:

```text
Key: <id>
Desc: <desc>
Estado: <estado>
Fase: <fase>
Origen: <file>:<line> (<símbolo>)
Deps: <A>, <B>
Assets: <ruta1>, <ruta2>
Notas:
  - <nota>
Variables:
  - <nombre>: <desc>
```

Las líneas sin valor se omiten.

`get --json`: incluye `id`, `desc`, `file`, `line` siempre; `estado`, `fase`, `simbolo`,
`notas`, `deps`, `assets` y `vars` con `omitempty`. Cada var es `{"name","desc"}`.

### `keys` / `status`

- `keys`: `<ID>\t<file>:<line>`; `--json` devuelve `[{"id","file","line"}]`; `--tree` arma un
  árbol de prefijos con dos espacios por nivel y hermanos alfabéticos. En `<file>` se escapan
  `\`, tab, newline y CR; el sufijo de `--tree` usa el mismo escape.
- Sin claves: salida vacía y stderr `no se encontraron claves //dicc:key`.
- `status`: siete estados en orden de precedencia:
  `SIN CONFIGURAR`, `CÓDIGO SUELTO`, `CON ERRORES`, `TAXONOMÍA SOLA`, `LISTO PARA INDEXAR`,
  `DESACTUALIZADO`, `OPERATIVO`. Plain y JSON.
- Plain de `status` muestra `dicc.toml`, `.dicc-cache/` y `dicc/` con `✅ presente` /
  `❌ ausente` (cache también `desactualizado`), seguido de las estadísticas de código,
  `Claves`/`Variables`/`Assets`, la línea `Validación:` (`n/a` en estados 1–2) y `Estado`;
  si no es `OPERATIVO` agrega `Sugerencia: <texto>`.
- `--json` de `status` es un objeto de 9 campos: `estado`, `dicc_toml`
  (`presente`, `dominios`, `subdominios`, `conceptos`), `cache` (`presente`, `fresco`),
  `dicc_dir` (`presente`, `archivos_md`), `codigo` (`archivos_go`, `con_directivas`,
  `sin_directivas`), `claves`, `variables`, `assets` y `validacion`
  (`{"errores","warnings"}` o `null` en estados 1–2). No usa `omitempty`.

## Ejemplos de consulta

```bash
# taxonomía implícita del código (sin dicc.toml)
dicc keys --tree

# búsqueda case-insensitive en ID y descripción
dicc find batalla

# listado compacto TOON
dicc ls --toon

# ficha completa y ubicación
dicc get CLI.menu.hubBattle.start
dicc path CLI.menu.hubBattle.start

# estado del proyecto
dicc status
```

Salidas ilustrativas:

```text
$ dicc keys --tree
CLI
  menu
    hubBattle
      start  cmd/menu.go:42

$ dicc find batalla
CLI.menu.hubBattle.start	cmd/menu.go:42	"Acceso al menú de batalla"

$ dicc ls --toon
keys[1]{id,file,line,desc,estado}:
  CLI.menu.hubBattle.start,cmd/menu.go,42,"Acceso al menú de batalla",hecho

$ dicc path CLI.menu.hubBattle.start
cmd/menu.go:42

$ dicc status | tail -3
Validación:             0 errores, 0 warnings

Estado: OPERATIVO
```

`get` en formato plano muestra el bloque de la sección anterior; `--json` devuelve los mismos
campos en JSON. Usá `--root <dir>` si el proyecto no está en el directorio actual.

## Cache

`.dicc-cache/` es incremental y transparente: `index` con y sin cache produce `dicc/`
idéntico byte a byte. Se puede borrar cuando se quiera. Agregalo a `.gitignore`:

```gitignore
.dicc-cache/
```

`--no-cache` está disponible en `check` e `index`; las consultas pueden crear/refrescar
el cache pero nunca escriben `dicc/` ni `dicc.toml`.

## Desarrollo

```bash
gofmt -l internal cmd
go build ./...
go vet ./...
go test ./... -count=1
```

## Instrucción para IA

```text
Este proyecto usa `dicc` como diccionario de términos.

Flujo de arranque:
  dicc init → dicc keys --tree → completar dicc.toml → dicc check → dicc index

Antes de asumir el significado de un término del dominio:
- dicc find <término>   → claves coincidentes con archivo:línea del código.
- dicc get <key>        → ficha completa de una clave.
- dicc path <key>       → solo archivo:línea.
- dicc ls --toon        → listado compacto de todo el diccionario.
- dicc keys --tree      → taxonomía implícita del código (sin dicc.toml).
- dicc status           → estado del proyecto.

Los comandos de consulta son de solo lectura y no requieren cargar el
diccionario entero en contexto. Preferí consultar antes que inferir.
```

## Prompts para IA

Estos prompts son autocontenidos: no asumen que la otra IA conozca `dicc`.
Si la otra IA no sabe qué es `dicc`, pegale primero el bloque **Estructuras** y
después el prompt que corresponda. Si el proyecto no está en el directorio
actual, agregá `--root <dir>` a los comandos.

### Estructuras que maneja `dicc`

`dicc` extrae un diccionario de términos desde comentarios Go y lo valida
contra `dicc.toml`.

#### En el código

Una key es un grupo de comentarios justo antes de una declaración Go:

```go
//dicc:key DOM.SUB.CORE.ALFA
//dicc:desc Descripción suficientemente larga
//dicc:estado hecho
func ALFA() {}
```

- `//dicc:key <ID>` abre la ficha.
- `//dicc:desc <texto>` describe el término.
- `//dicc:estado <valor>` es opcional.
- `//dicc:var`, `//dicc:nota`, `//dicc:deps` y `//dicc:asset` enriquecen la ficha.
- El `ID` tiene forma `DOMINIO.SUBDOMINIO.CONCEPTO.TÉRMINO`.
- El `ID` debe tener al menos 4 segmentos.
- Cada segmento cumple `^[A-Za-z][A-Za-z0-9_-]*$`, máximo 64 caracteres.

#### En `dicc.toml`

```toml
[DOM]
desc = "Dominio"

[DOM.SUB]
desc = "Subdominio"

[DOM.SUB.CORE]
desc = "Concepto"
```

- Los tres primeros segmentos del `ID` se corresponden con `DOM`, `SUB` y `CORE`.
- `desc` es obligatorio en los tres niveles.
- `archivo`, `max_fichas` y `max_lineas` son opcionales solo en el nivel concepto.
- Las keys del código no se declaran una por una en `dicc.toml`; se declaran los
  dominios, subdominios y conceptos que las agrupan.

### Prompt A — completar `dicc.toml` cuando ya existen keys

```text
Actuá como asistente de `dicc` en este proyecto.

Objetivo: completar o generar `dicc.toml` a partir de las keys que ya existen
en el código.

Reglas:
- No modifiques el código Go.
- No inventes keys nuevas.
- Usá las keys existentes como fuente de verdad.
- Mantené el formato de `dicc.toml` con dominio, subdominio y concepto.

Pasos:
1. Ejecutá `dicc init`.
2. Ejecutá `dicc keys --tree`.
3. Analizá las keys detectadas.
4. Creá o completá `dicc.toml` con:
   - dominio,
   - subdominio,
   - concepto,
   - `desc`.
5. Ejecutá `dicc check`.
6. Corregí D011, D012, D013, D108 y D109 sin tocar el código.
7. Ejecutá `dicc index`.
8. Ejecutá `dicc status`.

Seguimiento:
- Antes de empezar, describí el plan en tres líneas.
- Después de cada cambio, registrá qué hiciste.
- Al terminar, entregá:
  - keys detectadas,
  - conceptos creados o corregidos,
  - salida final de `dicc check`,
  - pendientes.
```

### Prompt B — agregar keys cuando el proyecto no las tiene

```text
Actuá como asistente de `dicc` en este proyecto.

Objetivo: detectar conceptos del dominio en el código, agregar las keys
correspondientes y crear o completar `dicc.toml`.

Reglas:
- Modificá solo comentarios Go y `dicc.toml`.
- No cambies la lógica del programa.
- No anotes helpers técnicos ni funciones triviales.
- Identificá conceptos de negocio, entidades, acciones y reglas del dominio.
- Cada key debe tener al menos 4 segmentos.
- Si ya existe una key equivalente, no la dupliques.

Pasos:
1. Ejecutá `dicc init`.
2. Ejecutá `dicc keys --tree`.
3. Analizá el código y detectá símbolos que representen conceptos del dominio.
4. Agregá `//dicc:key` y `//dicc:desc` justo antes de cada símbolo relevante.
5. Creá o completá `dicc.toml` con la taxonomía que agrupe esas keys.
6. Ejecutá `dicc check`.
7. Corregí D001, D002, D003, D008, D011, D012 y D013.
8. Ejecutá `dicc index`.
9. Ejecutá `dicc status`.

Seguimiento:
- Antes de empezar, describí el plan en tres líneas.
- Después de cada cambio, registrá:
  - qué key agregaste,
  - en qué símbolo,
  - en qué archivo,
  - qué concepto le corresponde en `dicc.toml`.
- Al terminar, entregá:
  - keys agregadas,
  - conceptos creados,
  - salida final de `dicc check`,
  - pendientes.
```

### Bloque de seguimiento común

```text
Antes de terminar, verificá y reportá:

1. Comandos ejecutados y su resultado.
2. Keys creadas, modificadas o reutilizadas.
3. Cambios en `dicc.toml`.
4. Diagnósticos finales de `dicc check`.
5. Si `dicc index` generó o actualizó documentación.
6. Qué quedó pendiente y por qué.

No des por terminado el trabajo si `dicc check` sigue con errores.
```
