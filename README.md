# dicc

`dicc` es una CLI en Go que extrae un **diccionario de términos** desde directivas
`//dicc:*` en el código, lo valida contra una taxonomía declarada en `dicc.toml` y lo
consulta desde la terminal o desde un **explorador visual local**. La generación de
markdown en `dicc/` se mantiene como salida legacy.

## Problema que resuelve

El significado de los términos del dominio queda disperso en conversaciones, documentos y
código. `dicc` mantiene ese vocabulario cerca del símbolo al que pertenece y lo expone en una
vista navegable sin que la IA tenga que cargar todo el diccionario en contexto.
`dicc explore` abre esa vista en el navegador, sin depender de los archivos Markdown.

## Enfoque: nombres para lo que se discute

`dicc` no documenta todo el código. Pone un **nombre estable** a los artefactos que
humanos e IA mencionan al hablar del proyecto, y resuelve ese nombre a
`archivo:línea` con `dicc find`, `dicc get` o `dicc path`.

| Artefacto | Se anota sobre | Ejemplo de key |
|---|---|---|
| Ventana, diálogo o popup | la función o struct Go que lo construye | `GUI.usuarios.dialogos.editar` |
| Tabla o grilla importante | la función, struct o var que la define | `GUI.usuarios.tablas.listado` |
| Función clave del dominio | la función | `GUI.usuarios.acciones.baja` |
| Variable importante | su `var` o el campo del struct | `GUI.usuarios.estado.actual` |
| Grupo de variables poco importantes | la `var` principal o el `type` que las agrupa | `GUI.usuarios.estado.sesion` |

La key no dice «una ventana emergente»: dice **cuál**. Un reporte como «la ventana
emergente de editar usuarios dio error» se vuelve
`GUI.usuarios.dialogos.editar dio error`, y `dicc path GUI.usuarios.dialogos.editar`
devuelve el archivo y la línea exactos aunque el diseño del diálogo sea malo o el
nombre en el código sea otro.

```go
//dicc:key GUI.usuarios.dialogos.editar
//dicc:desc Diálogo de edición de un usuario existente
//dicc:var nombreCampo Campo editable del nombre
//dicc:var rolCampo Selector de rol del usuario
func abrirDlgEditarUsuario(u Usuario) { /* ... */ }
```

Un grupo de variables poco importantes usa **una sola key**; cada variable va como
`//dicc:var` en esa ficha:

```go
//dicc:key GUI.usuarios.estado.sesion
//dicc:desc Grupo de variables de sesión del módulo de usuarios
//dicc:var usuarioActual Usuario logueado
var usuarioActual Usuario

//dicc:var GUI.usuarios.estado.sesion permisos Permisos activos
var permisos Permisos
```

- Se nombran artefactos del dominio, no helpers, getters, wrappers ni tests.
- Una key por artefacto; las variables que lo acompañan van como `//dicc:var`.
- La key se escribe una vez y se usa igual en el código, en `dicc.toml`, en bugs y en prompts.
- La key se anota sobre el símbolo Go que representa el artefacto: `dicc` no indexa
  archivos de UI, plantillas ni otros lenguajes.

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

### Con `go install`

```bash
go install github.com/aj130142/Dicc_yourProyect/cmd/dicc@latest
```

Para desarrollo local, `go install ./cmd/dicc` desde la raíz del repo.

Requisitos: Go 1.22 o superior. Solo dependencia externa: parser TOML.

## Flujo de arranque

```bash
dicc init                 # crea dicc.toml si no existe
dicc keys --tree          # muestra la taxonomía implícita del código
# editar dicc.toml con las claves y sus desc
dicc check                # valida el proyecto
dicc explore              # abre el explorador visual local
dicc index                # opcional/legacy: genera dicc/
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
dicc index  [--no-cache] [--root <dir>]     # legacy/opcional
dicc explore [--port N] [--root <dir>]
dicc ls     [--json|--toon|--plain] [--root <dir>]
dicc find   <texto> [--limit N] [--json|--toon|--plain] [--root <dir>]
dicc get    <key>   [--json|--plain] [--root <dir>]
dicc path   <key>   [--root <dir>]
dicc keys   [--tree] [--json] [--root <dir>]
dicc status [--json] [--root <dir>]
dicc help
dicc version
```

- `help`/`-h`/`--help` imprime la ayuda (exit `0`); `version`/`--version` imprime la
  versión (exit `0`).

- `explore` abre el explorador visual en `127.0.0.1`; `--port` default `8765` y `--port 0`
  elige un puerto libre. No escribe archivos ni necesita Node.js.
- `index` sigue disponible para generar `dicc/`, pero es legacy/opcional: el explorador no
  depende de esos Markdown.

- `--root` default `.`; acepta `--root <dir>` y `--root=<dir>`; flags antes o después de
  posicionales; el comando va primero.
- Exit codes: `0` éxito; `1` resultado negativo (errores de validación, key inexistente,
  `status` sin configurar/con errores); `2` uso incorrecto, root inválido o error de I/O.
- Default de formatos: plain. `--plain` explícito solo aplica a `ls`, `find` y `get`;
  `keys` usa `--json`/`--tree`; `status` usa `--json`; `path` no tiene formatos.

### `ls` / `find`

`find` acepta `--limit N` (entero positivo): muestra los primeros N resultados del orden
habitual y, si trunca, avisa en stderr `mostrando N de M coincidencias`. Sin `--limit` la
salida no cambia.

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

## Explorador visual

```bash
dicc explore [--port N] [--root <dir>]
```

Abre una interfaz local en `http://127.0.0.1:8765` (o el puerto elegido) para recorrer la
taxonomía, buscar por key o descripción, filtrar por estado, abrir fichas, seguir dependencias
y ver el origen `archivo:línea`.

- Es de solo lectura: no modifica código, `dicc.toml`, `dicc/` ni `.dicc-cache/`.
- Trabaja con el modelo vivo del proyecto; no usa los Markdown como fuente.
- El botón ⟳ recarga los datos. Los cambios en el código, `dicc.toml` o `dicc/` se ven al
  recargar; no hay watch en esta versión.
- Solo escucha en loopback. Para entrar desde otra máquina usá un túnel SSH:
  `ssh -N -L 8765:127.0.0.1:8765 usuario@maquina`.
- Con `--port 0` el sistema elige un puerto libre y la URL se imprime al arrancar.
- `dicc index` sigue generando `dicc/` como salida legacy para publicación o lectura directa.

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
Este proyecto usa `dicc` para nombrar sin ambigüedad sus artefactos importantes:
ventanas y diálogos, tablas, funciones clave y variables o grupos de variables.

Cada artefacto tiene un nombre estable (key), por ejemplo:
  GUI.usuarios.dialogos.editar

Antes de tocar código:
- Si un pedido menciona algo ambiguo ("la ventana emergente", "la tabla",
  "la variable de sesión"), resolvelo a una key antes de editar:
    dicc find <término>   → keys candidatas con archivo:línea.
    dicc get <key>        → ficha completa (desc, variables, notas, deps).
    dicc path <key>       → solo archivo:línea.
    dicc ls --toon        → listado compacto de todo el diccionario.
    dicc keys --tree      → taxonomía del código (sin dicc.toml).
    dicc status           → estado del proyecto.
- Probá sinónimos: ventana/diálogo/popup, tabla/listado/grilla.
- Si hay varios candidatos, preguntá cuál es. No adivines.
- Si el artefacto no tiene key, proponé un nombre antes de seguir.

Al reportar bugs o pedir cambios, usá la key, no una descripción:
  "GUI.usuarios.dialogos.editar falla al guardar".
Un artefacto con mal diseño o mal nombre en el código igual se nombra por su key.

Los comentarios //dicc:* se escriben sobre el símbolo Go que representa el
artefacto; no se comenta helpers, getters, tests ni código generado.

Flujo de arranque:
  dicc init → dicc keys --tree → completar dicc.toml → dicc check → dicc index

Las consultas son de solo lectura y no requieren cargar el diccionario entero
en contexto. Preferí consultar antes que inferir.
```

## Prompts para IA

Elegí el prompt según el momento:

- **Prompt 0 — opción C**: extrae el criterio de un proyecto que ya existe.
- **Prompt 1 — normal**: ejecuta ese criterio; usalo después de la opción C.
- **Prompt 1 — corta**: todo en uno, con un resumen del criterio.
- **Prompt 2**: las keys existen y solo falta completar `dicc.toml`.
- **Prompt 3**: hay un bug o un cambio descrito con ambigüedad.

Cada prompt explica lo mínimo que necesita. Si la IA no conoce `dicc`, pegá antes
la **Instrucción para IA**. Si el proyecto no está en el directorio actual, agregá
`--root <dir>` a los comandos.

Para un proyecto ya creado: Prompt 0 — opción C → Prompt 1 — normal. La versión
corta ya incluye el criterio resumido y se usa sola.

### Prompt 0 — opción C: criterio desde el proyecto existente

**Solo extracción**: lee el proyecto, deduce su criterio y devuelve un informe.
No escribe comentarios ni cambia `dicc.toml`.

```text
Objetivo: extraer el criterio de nombrado de ESTE proyecto ya creado, en lugar
de imponer uno genérico. No escribas comentarios ni cambies `dicc.toml`;
devolveme un informe.

Leé, en este orden:
1. `dicc keys --tree`, `dicc ls --toon` y `dicc status`: keys, descripciones y
   estado actual.
2. `dicc.toml`: dominios, subdominios y conceptos declarados.
3. README, docs, issues y textos de UI, si existen: cómo llama el proyecto a sus
   artefactos.
4. El código Go: símbolos, directivas //dicc:* y módulos.

Informe:
A. Convención observada (si hay keys):
   - idioma y casing de keys y descripciones;
   - primer segmento que usan (GUI, CORE, API, CLI, ...);
   - granularidad: una key por pantalla, por flujo, por entidad;
   - qué se documenta como //dicc:var y qué no;
   - qué tipo de símbolo recibe key (func, type, var, campo).

B. Criterio para este proyecto, con ejemplos reales (archivo:línea):
   - GUI: qué pantallas, diálogos, popups, formularios, menús o tablas merecen
     key; qué botones, campos o acciones van como //dicc:var de la ventana.
   - CORE: qué funciones, flujos, reglas, entidades, endpoints, jobs o
     integraciones merecen key; qué helpers, getters y plomería no.
   - Variables importantes: cuándo llevan key propia.
   - Variables agrupadas: cuándo una key de grupo y //dicc:var por variable,
     y dónde se ancla la key (type, var principal, primera var de un bloque).

C. Reglas reutilizables: 3 a 7 bullets que respondan "¿esto lleva key o no?",
   listos para pegar en AGENTS.md o pasarle al Prompt 1.

D. Inconsistencias:
   - keys duplicadas o nombres técnicos en vez del vocabulario del usuario;
   - artefactos importantes sin key;
   - keys en helpers o variables que deberían estar agrupadas.

E. Lista propuesta: artefacto, tipo (GUI/CORE/variable/grupo), símbolo
   (archivo:línea), key propuesta, por qué se menciona, y si va como key o como
   //dicc:var. Cada candidato debe existir en el código.

Si el proyecto no tiene keys, decí "sin convención previa" y proponé una basada
en su vocabulario. Si no podés leer README/docs/issues, decilo y usá solo el
código. Si hay dudas, preguntá antes de proponer.
```

### Prompt 1 — versión normal (la IA comenta código)

**Versión normal**: ejecución completa sobre el criterio de la opción C. Usala
como referencia para escribir las keys.

```text
Objetivo: que los artefactos importantes del proyecto tengan una key estable,
para nombrarlos sin ambigüedad al pedir cambios o reportar bugs. No es solo
para GUI: la misma idea se aplica a comandos, endpoints, jobs, flujos, entidades
y variables de estado.

Qué hacés:
1. Ejecutá `dicc init` y `dicc keys --tree` para ver qué está nombrado.
2. Recorré el código Go y armá una lista de candidatos. Para cada uno:
   key propuesta, símbolo Go (archivo:línea), descripción de una línea que se
   entienda sin leer el código y por qué se menciona al hablar del proyecto.
   Priorizá lo que se toca seguido o genera ambigüedad; no hace falta cubrir todo
   el proyecto de una vez. Si no sabés cómo llama el usuario a un artefacto,
   preguntale antes de proponer la key.
3. Mostrame la lista agrupada por módulo o área y esperá mi confirmación antes
   de escribir.
4. Agregá los comentarios y completá `dicc.toml`.
5. Ejecutá `dicc check`, `dicc index` y `dicc status`.

Criterio:
Aplicá el criterio que devolvió el Prompt 0 — opción C (o el que esté en
AGENTS.md). Si no lo tenés, resumí: nombrá lo que una persona mencionaría al
pedir un cambio o reportar un bug; no comentes helpers, plomería ni código
generado. Un grupo de variables poco importantes lleva UNA key y cada variable
va como //dicc:var.

Dónde va el comentario:
- //dicc:key y //dicc:desc van juntos, justo arriba del símbolo y sin línea
  en blanco en el medio.
- //dicc:var también necesita un símbolo abajo; puede compartir el bloque
  con la key.
- En var (...), la key va arriba de la primera variable del bloque, no arriba
  de "var (" (da D006).
- Si las variables del grupo están dispersas, la key va arriba de la principal
  y cada //dicc:var lleva la KeyID explícita:
  //dicc:var DOM.SUB.CONCEPTO.GRUPO <nombre> <desc>.
- Si hay un type que agrupa las variables, anclá la key ahí.

Formato:
- Key de al menos 4 segmentos: DOM.SUB.CONCEPTO.TÉRMINO.
  Ejemplo: GUI.usuarios.dialogos.editar
- Cada segmento empieza con letra y sigue con letras, números, guion o
  guion_bajo; máximo 64 caracteres.
- `dicc.toml`: dominio → subdominio → concepto, con descripción obligatoria.
  Los tres primeros segmentos de la key son ese dominio, subdominio y concepto;
  las keys no se declaran una por una.

Ejemplo:
    //dicc:key GUI.usuarios.dialogos.editar
    //dicc:desc Diálogo de edición de un usuario existente
    //dicc:var nombreCampo Campo editable del nombre
    func abrirDlgEditarUsuario(u Usuario) { ... }

Reglas:
- Modificá solo comentarios Go y `dicc.toml`; no cambies la lógica.
- Nombrá el artefacto con el vocabulario del usuario, no con el nombre técnico
  del símbolo; la key debe sobrevivir a un refactor.
- Reusá conceptos y keys existentes; no dupliques.
- Si un artefacto tiene mal diseño o mal nombre en el código, igual se nombra.
```

### Prompt 1 — versión corta (la IA comenta código)

**Versión corta**: el mismo objetivo en menos líneas. Usala en proyectos chicos
o para una primera pasada rápida.

```text
Objetivo: que los artefactos importantes del proyecto tengan una key estable
para nombrarlos sin ambigüedad al pedir cambios o reportar bugs. No es solo
para GUI.

Qué hacés:
1. Ejecutá `dicc init` y `dicc keys --tree` para ver qué está nombrado.
2. Recorré el código Go y proponeme una lista: key, símbolo (archivo:línea),
   descripción de una línea y por qué se menciona al hablar del proyecto.
   No hace falta cubrir todo; priorizá lo que se toca seguido o genera ambigüedad.
3. Esperá mi confirmación antes de escribir.
4. Agregá //dicc:key + //dicc:desc sobre cada símbolo y completá `dicc.toml`.
5. Ejecutá `dicc check`, `dicc index` y `dicc status`.

Qué comenta:
Nombrá lo que una persona mencionaría al pedir un cambio o reportar un bug:
pantallas, diálogos, tablas, comandos, endpoints, jobs, flujos, entidades,
variables de estado. La key va sobre el símbolo que mejor represente el artefacto
(func, type, var o handler); si no hay uno solo, usá el principal.
Un grupo de variables poco importantes usa UNA key y cada variable va como
//dicc:var; no recibe key individual.
No comentes helpers, getters, plomería técnica, código generado ni vendor.

Formato:
- Key de al menos 4 segmentos: DOM.SUB.CONCEPTO.TÉRMINO.
- Cada segmento: letra inicial, luego letras/números/guion/guion_bajo; máximo 64.
- Los tres primeros segmentos son dominio, subdominio y concepto; las keys no se
  declaran una por una en `dicc.toml`.
- //dicc:key y //dicc:desc van juntos, justo arriba del símbolo, sin línea en
  blanco en el medio.
- En var (...), la key va arriba de la primera variable, no de "var (".
- //dicc:var de variables dispersas: //dicc:var KEY.DEL.GRUPO <nombre> <desc>.

Reglas:
- Modificá solo comentarios Go y `dicc.toml`; no cambies la lógica.
- Nombrá con el vocabulario del usuario; la key debe sobrevivir a un refactor.
- Reusá conceptos y keys existentes; no dupliques.
- Si un artefacto tiene mal diseño o mal nombre en el código, igual se nombra.
```

### Prompt 2 — completar la taxonomía (la IA no comenta código)

```text
Objetivo: que todas las keys que ya existen en el código tengan su lugar en
`dicc.toml`, sin tocar los comentarios.

Qué hacés:
1. Ejecutá `dicc keys --tree` y `dicc status`.
2. Agrupá las keys por dominio → subdominio → concepto: los tres primeros
   segmentos de cada key ya indican el grupo.
3. Escribí solo `dicc.toml`, con descripción en los tres niveles.
4. Ejecutá `dicc check` y corregí lo que reporte. Después `dicc index` y
   `dicc status`.

Qué NO hacés:
- No agregás, quitás ni renombrás `//dicc:*` en el código.
- No inventás keys para símbolos que no las tienen.
- No cambiás código Go.

Si una key no encaja en ningún concepto, no la fuerces: reportala.
```

### Prompt 3 — ubicar un bug o un cambio (la IA usa los nombres)

```text
Objetivo: saber exactamente qué artefacto toca este pedido antes de editar:
"<pegá el bug o el cambio>"

Qué hacés:
1. Marcá los términos ambiguos: "la ventana emergente", "la tabla", "el botón".
2. Buscá la key: `dicc find <término>`; probá sinónimos. Si no aparece,
   `dicc ls --toon` muestra el diccionario completo.
3. Si hay varios candidatos, mostralos con su descripción y preguntame cuál es.
4. Si no hay key, decime qué artefacto es, su archivo:línea, y proponeme una key.
   Si lo confirmo, agregala como //dicc:key + //dicc:desc sobre el símbolo.
5. Leé el archivo:línea de la key confirmada y recién ahí proponé el cambio.

Nombrá el artefacto por su key en todo momento:
  "GUI.usuarios.dialogos.editar falla al guardar",
no "la ventana emergente falla".
```

### Seguimiento común

```text
Antes de terminar, verificá y reportá:
1. Qué artefactos nombraste o actualizaste y con qué key.
2. Qué símbolos recibieron //dicc:key, //dicc:desc o //dicc:var.
3. Qué partes de `dicc.toml` cambiaste.
4. Resultado de `dicc check` (sin errores) y de `dicc index`.
5. Qué quedó pendiente y por qué.

No des el trabajo por terminado si `dicc check` sigue con errores.
```
