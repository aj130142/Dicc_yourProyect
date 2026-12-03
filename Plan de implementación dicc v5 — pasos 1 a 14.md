# Plan de implementación `dicc` v5 — pasos 1 a 14

Documento de trabajo que acompaña a `Plan de desarrollo de dicc.md`. Contiene el desglose
ejecutable de los 14 pasos, las decisiones tomadas, las interpretaciones fijadas para los puntos
grises de la spec y los riesgos.

## Contexto y estado inicial

- Directorio `/home/josue/Documents/Programacion/dicc` vacío salvo el plan v5.
- Go 1.27.4 disponible (`/usr/local/go/bin/go`), proxy `proxy.golang.org` accesible (BurntSushi no está en caché local).
- No es repositorio git. No se inicializa ni se hacen commits salvo pedido explícito.
- Dependencia externa única permitida: `github.com/BurntSushi/toml`.

## Decisiones acordadas con el usuario

1. **Librería TOML:** `github.com/BurntSushi/toml`.
2. **Modo de trabajo:** corrida continua 1→14 con gates; solo se frena si un gate falla.
3. **`keys --tree --json`:** error de uso, exit 2 (la spec no define esa combinación).

## Interpretaciones fijadas (puntos grises de la spec)

Estas son las lecturas que la implementación adoptará; son consistentes con el espíritu de la spec.

- **KeyID inválido en `var`:** se valida con §3.1 y emite el primer diagnóstico aplicable
  (D001 → D003 → D002); la var se descarta. El mensaje cita el ID referenciado.
- **Aviso "el código tiene diagnósticos"** (`aviso: el código tiene diagnósticos; corré dicc check`)
  aplica a `ls`, `find`, `get`, `path` y `keys`. `status` no lo imprime: hace `Check` y reporta
  su propio resultado.
- **`CachePresent`:** `false` si `.dicc-cache/model.json` existe pero es ilegible/corrupto.
- **Longitudes "en caracteres":** se miden en runas (`utf8.RuneCountInString`), igual que
  las longitudes de `desc`.
- **Determinismo:** iteración ordenada en todas partes (archivos, keys, deps, conceptos, vars,
  assets). `sort.Strings` sobre rutas con `/`.
- **D017:** se reporta en el origen de la var (línea del símbolo asociado; si no hay, línea de
  la directiva).
- **D110 en el arnés de errores:** la carpeta se agrega recién en el paso 10 (cache.go), no en
  el paso 8. En el paso 8 el arnés lee 29 carpetas + D111/D112 construidos por código.
- **`Project`:** omite en silencio las keys fuera de taxonomía (ya hay D013/D011-B y `index`
  no escribe). Si taxonomía ausente o vacía, devuelve mapa vacío.
- **`init`:** sin escaneo, sin crear `dicc/` ni `.dicc-cache/`; idempotente; no existe `--force`.
- **Consultas:** crean/refrescan `.dicc-cache/` si pueden; cualquier fallo de escritura es
  silencioso.
- **Cache:** no guarda nada que dependa del disco (por eso `Asset.Exists` no existe y D010 se
  evalúa siempre en `Validate`). Los diagnósticos del parser viajan dentro de `FileModel`.
- **Exclusión de escaneo:** `.dicc-cache/` queda excluido por empezar con `.`; `dicc` se
  excluye solo si es hijo directo de la raíz.
- **`--root`:** se valida en todos los comandos (debe existir y ser directorio) → exit 2 si no.

## Puertas (gates)

Al cierre de cada paso: `gofmt -l internal cmd` limpio, `go build ./... && go vet ./... && go test ./...`.
(`testdata/` puede contener `.go` inválidos a propósito, por eso `gofmt` no barre el repo entero.)
No se avanza al paso N+1 con tests rojos.

---

## Paso 0 — Setup

- `mkdir -p internal/index internal/cli cmd/dicc testdata`.
- `go mod init dicc`; fijar `go 1.22` en `go.mod` (la toolchain es 1.27).
- Agregar `github.com/BurntSushi/toml`.
- Gate: `go build ./...`.

## Paso 1 — Modelo y diagnósticos

Archivos: `internal/index/model.go`, `internal/index/diagnostics.go`, tests.

- Tipos exactos de §2.1: `Origin{File, Symbol, Line}`, `Key{ID, Desc, Estado, Fase, Notas,
  Deps, Assets, Origin}`, `Var{KeyID, Name, Desc, Origin}`, `Asset{Path, KeyID, Embedded,
  Origin}`, `FileModel{Path, Hash, MTime, Size, Directives, Keys, Vars, Assets, Diagnostics}`,
  `ProjectModel{Files map[string]*FileModel, Keys map[string]*Key, Vars, Assets}`,
  `EstadosValidos = {pendiente, en_progreso, hecho, deprecado}`.
- §5.1: `Severity` (Error < Warning), `Diagnostic{Code, Severity, File, Line, Message, Fix}`
  con `Fix` siempre vacío, `HasErrors`, `SortDiagnostics`, `Hint`.
- `SortDiagnostics`: errores primero; dentro de cada grupo por `Code`, `File`, `Line`,
  `Message` (orden de bytes).
- `Hint` D011-A con los 5 pasos exactos; D011-B con una línea.
- Tests: orden estable del sort, `HasErrors`, textos de `Hint`, severidad.

## Paso 2 — Escaneo

Archivo: `internal/index/scan.go`, test `TestScanExclusiones`.

- `func ScanFiles(root string) ([]string, error)`.
- `filepath.WalkDir` (no sigue symlinks). Reglas evaluadas sobre componentes relativos a la
  raíz:
  - incluir `*.go` salvo `*_test.go`;
  - omitir directorios cuyo nombre empiece por `.` o `_`, y los llamados `vendor`, `testdata`,
    `node_modules`;
  - omitir `dicc` solo si está directamente en la raíz;
  - no seguir enlaces simbólicos (ni archivos ni directorios);
  - raíz inexistente o que no es directorio → error.
- Devolver rutas relativas con `/`, ordenadas con `sort.Strings`.
- Test con árbol temporal: symlink a archivo y a directorio, `.oculto/`, `_priv/`, `vendor/`,
  `testdata/`, `node_modules/`, `dicc/` en la raíz vs `sub/dicc/`, `foo_test.go`, `sub/foo.go`.

## Paso 3 — Parser

Archivo: `internal/index/parser.go`, tests de asociación y de diagnósticos de etapa 3.

- `func ParseFile(absPath, relPath string) (*FileModel, error)`; `error` solo para fallo de
  lectura. Todo lo demás son diagnósticos en `FileModel.Diagnostics`.
- Leer bytes, `os.Stat`, SHA-256 hex (`Hash`), `MTime` UnixNano, `Size`.
- `parser.ParseComments`; error de sintaxis → D018, 0 keys, 0 vars, `Directives=0`.
- Directivas: prefijo exacto `//dicc:`; nombre hasta el primer espacio; resto recortado.
  `/* */` nunca es directiva. Nombre desconocido → D004.
- Gramática §3.1: `^[A-Za-z][A-Za-z0-9_-]*$`, segmento ≤64, ≥4 segmentos, sin nombres
  reservados Windows. Orden D001 → D003 → D002; la key se descarta con las directivas de su
  grupo y solo se reporta el diagnóstico del ID.
- Asociación §3.3:
  - grupo = `*ast.CommentGroup` con ≥1 línea de directiva;
  - declaración asociada = elemento que empieza en la línea inmediatamente posterior al fin
    del grupo (FuncDecl, GenDecl de una spec, spec dentro de GenDecl con paréntesis, campo de
    struct, método de interface);
  - `Symbol`: `Nombre` para funciones, `Receptor.Nombre` para métodos, `Nombre` para
    tipos/const/var, `Tipo.Campo` para campos;
  - sin declaración asociada y con `key`/`var` → D006;
  - key vigente de un `var` sin KeyID: key del mismo grupo; si no, la key cuya declaración
    asociada contiene al grupo (la más interna, vía índice de rangos AST).
- Semántica de directivas: D005 (salvo `desc` vacía), D008 (sin `desc`), D101 (`desc` vacía),
  D102 (<10 runas), D107 (estado inválido, se conserva el valor), D014 (bloque sin `key`),
  D015 (no repetible repetida; se conserva la primera).
- `var`: separación por espacios; primer token con `.` → KeyID explícito (padre aunque no haya
  key vigente; sintaxis §3.1); luego nombre (falta → D005) y desc (puede ser vacía).
- Assets §3.4: ruta relativa al directorio del `.go`, `path.Clean`, guardada respecto a la raíz.
  `Embedded` si en el mismo archivo hay `//go:embed` cuyo patrón (sin comillas ni `all:`) es
  igual, matchea con `path.Match`, o es directorio contenedor. Sin embed → D105. El parser no
  toca el disco para assets.
- `Directives` cuenta todas las líneas de directiva halladas en los comentarios del AST.
- Origen: `Origin.Line` = línea del símbolo; si no hay símbolo (D006), línea de la directiva.
  Los diagnósticos del parser van en la línea de la directiva (D105 también).

## Fase 3 — correcciones post-contratest (3.1–3.5)

Resultado del contratest adversarial (`doc/test/dicc-contratest/CONTRATEST.md`): 4 bugs reales
(2 medios, 2 bajos) y 7 ambigüedades. Esta fase corrige los 4 bugs, fija las decisiones sobre las
ambigüedades y deja regresiones. Todo en `internal/index/parser.go` y tests nuevos.

### 3.1 Embed (`//go:embed`, M1 + M2 + comillas)

- Sustituir el escaneo manual por `ast.ParseDirective(text)`; aceptar solo `Tool=="go"` y
  `Name=="embed"` (rechaza `//go:embedded`, `//go:embedx`).
- Tokenizador `splitEmbedPatterns(d.Args)`: separa por espacios/tabs respetando `"..."` y
  `` `...` ``, y quita `all:` antes de la comilla.
- `matchEmbed`: si `pat == "."`, cubrir cualquier asset relativo que no sea absoluto ni empiece
  por `../`.
- Tests: prefijo falso → D105 y `Embedded=false`; `.` en raíz → sin D105; `.` con `../` → D105;
  `"my file.txt"` y `all:"my dir"` → sin D105; control `//go:embed static` sigue cubriendo.

### 3.2 Asociación AST (B1 + B2 + desempate de una línea)

- `recvTypeName`: agregar `case *ast.ParenExpr` (receptor `(T)` → `T.M`).
- Interface: registrar métodos solo si `len(m.Names) > 0` (los tipos embebidos no son métodos).
- `associated`: desempate por **mayor span** (el más externo); si empatan, el `pos` menor.
- Tests: receptor parentizado; interface embebida bajo key → D006 con `Symbol=""`; método de
  interface → `Nombre`; `type S struct{ X int }` → `S`; `type I interface{ M() }` → `I`;
  `const (A = 1)` → `A`.

### 3.3 Vars y keys (var sin padre/símbolo y key sin argumento)

- `processVar`: resolver el padre; emitir D006 si no hay declaración asociada; recién después, si
  no hay padre emitir D014 y descartar. Resultado literal: D006 + D014 cuando ambas condiciones se
  cumplen.
- Key sin argumento: emitir D005 y seguir procesando el resto del grupo con `blk=nil` (la
  `desc`/bloques dan D014; una var explícita se procesa).
- Tests: var al EOF → D006 + D014 y 0 vars; var sobre un `return` dentro de función con key →
  D006 y var conservada; key sin arg + desc → D005 + D014 y 0 keys; key sin arg + var explícita →
  D005; `estado` vacío seguido de `estado hecho` → solo D005 y `Estado="hecho"`; key sobre
  `var _ = 0` → `Symbol="_"` sin D006.

### 3.4 Posiciones físicas (`//line`)

- Reemplazar `fset.Position(pos).Line` por `fset.PositionFor(pos, false).Line` en todo el parser;
  `File` siempre es la ruta relativa real.
- D018: usar el `file` devuelto por `parser.ParseFile` y mapear `scanner.Error.Pos.Offset` con
  `tf.PositionFor(tf.Pos(offset), false).Line`; fallback a la línea actual si no hay `file`/offset.
- Test: con `//line foo.go:100`, key física 4 y desc "corta" física 5 → D102 en línea 5 y
  `Key.Origin.Line=6`.

### 3.5 Cierre de la fase

- Incorporar las regresiones en `internal/index/parser_regression_test.go` (mínimo de los 4 bugs +
  decisiones; opcionalmente importar la matriz completa del contrattest resolviendo helpers).
- Actualizar este documento y el apartado de interpretaciones con: desempate externo, D006+D014,
  D005+procesar, línea física, `Asset.Origin.Symbol` = símbolo del grupo, `_` como nombre válido.
- Re-copiar a `/tmp/dicc-contratest`, actualizar las sondas que afirmaban el comportamiento viejo
  (asociación de una línea, var al EOF, key sin argumento, `//line`) y verificar que los 4 tests de
  bug pasan, que la matriz A–L sigue pasando y que el gate normal queda verde.

Gate de la fase: `gofmt -l internal cmd` limpio, `go build ./... && go vet ./... && go test ./...` y
contratest 35/35 en la copia actualizada.

**Resultado (2026-11-30):** implementado y verificado. Los 4 bugs corregidos tienen regresión en
`internal/index/parser_regression_test.go`; la matriz A–L y los 35 tests del contratest pasan en
`/tmp/dicc-contratest` con el parser corregido; `gofmt -l`, `go build`, `go vet` y `go test`
quedan limpios. Decisiones adicionales fijadas: desempate por declaración más externa, D006+D014,
D005 + procesar grupo, líneas físicas con `//line`, `Asset.Origin.Symbol` = símbolo del grupo y `_`
como nombre válido.

## Paso 4 — Taxonomía

Archivo: `internal/index/taxonomy.go`, tests.

- `LoadTaxonomy(root) (*Taxonomy, []Diagnostic, error)`: lee `dicc.toml` con decode genérico
  BurntSushi para detectar campos desconocidos.
- Estructura `[CLI]` / `[CLI.menu]` / `[CLI.menu.hubBattle]`: dominio → subdominio → concepto;
  4.º nivel → D012.
- Campos: dominio/subdominio solo `desc`; concepto `desc`, `archivo`, `max_fichas`,
  `max_lineas`. Campo desconocido, tipo equivocado, `max_*` no entero positivo, escalar en la
  raíz → D012.
- Nombres de tabla cumplen la regla de segmento y no pueden ser `desc`, `archivo`,
  `max_fichas`, `max_lineas`; `archivo` cumple la regla de segmento. Si no → D012.
- Concepto sin `desc` o vacía → D108; `archivo` == nombre del concepto → D109.
- Ausente → `Taxonomy{Missing:true}` + D011-A. Todos los diagnósticos con `File="dicc.toml"`.
- API: `Contains(keyID) (bool, detalle)` mirando los 3 primeros segmentos (detalle
  `dominio "X"` / `subdominio "X"` / `concepto "X"`); `Empty()` true si no hay conceptos.
- Tests: 3 niveles OK; 4 niveles; ausente; esqueleto de `init` (sin diagnósticos, `Empty()`).

**Resultado (2026-11-30):** implementado y verificado. `internal/index/taxonomy.go` +
`taxonomy_test.go`; taxonomía parcial con todos los D012 deterministas, `<id>` completo,
D011-A en `dicc.toml`. Dependencia `BurntSushi/toml v1.4.0` reincorporada como directa.
Gate: `gofmt -l`, `go build`, `go vet` y `go test -count=1` limpios.

### Fase 4.1 — corrección post-contratest

**Bug A1:** los nombres de tabla (dominio/subdominio/concepto) y `archivo` no aplicaban el máximo
de 64 caracteres de §3.1/§4.1 (`validSegment` no controla longitud; solo `validateKeyID` lo hacía).

- Fix: `validTaxonomySegment(s) = validSegment(s) && utf8.RuneCountInString(s) <= maxSegmento`,
  usada en `validTableName` y en la validación de `archivo`. No se toca `validSegment` para no
  romper el orden D001→D003→D002 del parser.
- Regresiones en `taxonomy_test.go`: dominio/subdominio/concepto de 65 → un D012 y subárbol
  omitido; `archivo` de 65 → D012 y `Archivo=""`; controles de 64 sin diagnóstico.

**Ambigüedades decididas (se mantienen y documentan):** `desc="   "` no es vacía (no D108);
nombres de campo prohibidos exactos (`DESC` válido; los reservados Windows sí son
case-insensitive); un cuarto nivel implícito deja al concepto padre sin desc (D012 + D108); root
inexistente o symlink roto → D011-A (la CLI validará el root); `Contains` con menos de 3
segmentos usa nombre vacío (defensivo); el orden D108/D109 es determinista y `SortDiagnostics`
lo resuelve por código; las cascadas D012+D108/D109 son consecuencia de la taxonomía parcial.

**Resultado (2026-11-30):** bug corregido; `TestTaxContratest` completo verde en
`/tmp/dicc-contratest-f4` (22 tests / 92 entradas); gate del repo limpio.

## Paso 5 — Agregado

Archivo: `internal/index/aggregate.go`, tests.

- `Aggregate(files map[string]*FileModel) (*ProjectModel, []Diagnostic)`, sin taxonomía.
- Recorrer archivos ordenados por ruta; keys por línea.
- D007: gana la primera `(File,Line)`; las demás se reportan citando la ganadora y se
  descartan junto con sus vars, assets y deps.
- D009: cada dep que no es key del modelo.
- D017: cada var con KeyID inexistente; la var se descarta.
- D106: ciclos en el grafo de deps (incluido autociclo) con componentes fuertemente conexas;
  un único ciclo por componente no trivial, hallado con DFS visitando IDs en orden alfabético,
  rotado para empezar por el menor ID, reportado en el origen de ese primer ID.
- Aplanar `Vars` y `Assets` ordenados por `(File, Line)`.
- Tests: cita de la ganadora sea cual sea el orden; D009; D017; D106 simple y con autociclo;
  orden de aplanado.

**Resultado (2026-11-30):** implementado y verificado. `internal/index/aggregate.go` +
`aggregate_test.go`. Decisiones aplicadas: vars/assets se descartan por **archivo perdedor**;
D009 **un diagnóstico por ítem**; D106 con DFS por SCC desde el menor ID, vecinos alfabéticos y
primer back-edge rotado al menor del ciclo. Tests: D007 intra/inter archivo con cita y
attachments, D009, D017, D106 simple/autociclo/tres nodos/dos componentes/varios ciclos
determinista, flatten ordenado, diagnósticos del parser intactos y determinismo. Gate:
`gofmt -l`, `go build`, `go vet` y `go test -count=1` limpios.

### Fase 5.1 — corrección post-contratest

**Bug B1 (robustez):** `Aggregate` panica si el mapa `files` contiene una entrada nil
(`len(fm.Keys)`). La spec no define ese caso, pero no debe romper el pipeline.

- Fix: `if fm == nil { continue }` en los dos recorridos (D007 y flatten). `ProjectModel.Files`
  conserva la entrada nil; no se muta el mapa.
- Regresiones: `TestAggregateNilFileModel` (nil solo) y `TestAggregateNilMezcladoConValido`.

**Ambigüedades decididas (se mantienen y documentan):** `FileModel.Path` vs clave del mapa vs
`Origin.File` (invariante real: `clave == Path`; mensajes usan `Origin.File`); D009 ordenado por ID
(Check lo reordena); duplicados con misma `(File,Line)` y distinto/mismo ID; `Var` con KeyID vacío;
vars/assets con `(File,Line)` y nombre/path repetidos; D106 con varios ciclos en una SCC (decision
fija de primer back-edge rotado); IDs case-sensitive.

**Resultado (2026-11-30):** bug B1 corregido; `TestAggCT` completo verde en
`/tmp/dicc-contratest-f5` (25 tests / 60 entradas); gate del repo limpio.

## Paso 6 — Validación

Archivo: `internal/index/validate.go`, tests.

- `Validate(p, t, root) []Diagnostic`.
- D010: por cada asset, si es absoluta, escapa de la raíz (`../`) o `os.Stat` falla.
- Si `t.Missing`: termina (ya se emitió D011-A).
- Si `t.Empty()` y hay ≥1 key: un solo D011-B con `N` = cantidad de keys; no D013.
- Si no: por cada key en orden alfabético, si `Contains` falla → D013.
- D104: por cada concepto declarado sin keys en el modelo.
- Tests: `TestCheckSinDiccToml` (un D011-A, ningún D013), `TestCheckDiccTomlVacioConClaves`
  (un solo D011-B, ningún D013), D010 (absoluta, `../`, inexistente), D013, D104.

**Resultado (2026-11-30):** implementado y verificado. `internal/index/validate.go` +
`validate_test.go`. D010 con escape `..`/`../`, absolutas y `Stat`; cortes por nil/Missing y por
D011-B; D013 por ID con detalle de `Contains`; D104 con conjunto de conceptos usados y orden
determinista. Gate: `gofmt -l`, `go build`, `go vet` y `go test -count=1` limpios.

### Fase 6.1 — corrección post-contratest

**Bug B1 (robustez):** `Validate` panica si `ProjectModel.Keys` contiene un `*Key` nil y la key
está fuera de taxonomía (`k.Origin`). La spec no define ese caso, pero no debe romper el pipeline.

- Fix: un `*Key` nil se ignora en todo: D013 lo saltea, D011-B cuenta solo keys no nil y D104 no
  marca conceptos usados por entradas nil.
- Regresiones en `validate_test.go`: solo-nil, nil no marca usado, mezcla con key válida, Empty con
  nil + 1 válida (`N=1`) y Empty con solo nil (sin D011-B).

**Ambigüedades decididas (se mantienen y documentan):** `Validate(p=nil)` devuelve nil; D010 con
path vacío/`.`/escape interno `a/../../x`/symlink/permisos/backslashes (no se aplica `path.Clean`:
el parser normaliza); D013 con keys <3 o exactamente 3 segmentos (Validate no valida gramática);
D104 jerárquico vs lexicográfico y keys <3 ignoradas; orden D010 según `Assets`; D011-B en
`dicc.toml:0`; IDs case-sensitive.

**Resultado (2026-11-30):** bug B1 corregido; `TestValCT` completo verde en
`/tmp/dicc-contratest-f6` (18 tests / 47 entradas); gate del repo limpio.

## Paso 7 — Proyección

Archivo: `internal/index/project.go`, tests.

- `Project(p, t) (map[string]string, []Diagnostic)`: clave = ruta relativa a la raíz
  (`dicc/<dom>/<sub>/<base>.md`), valor = contenido. Mapa vacío si `t.Missing` o `t.Empty()`.
- Base = `Concepto.Archivo` si está declarado; si no, el nombre del concepto.
- Partición §7.2: umbrales 50 fichas / 800 líneas o `max_fichas` / `max_lineas`; se supera si
  alguno se excede estrictamente. Si se supera y todas las keys tienen ≥5 segmentos: un
  `dicc/<dom>/<sub>/<base>/<seg4>.md` por valor del 4.º segmento, sin `<base>.md`. Si alguna
  tiene exactamente 4 segmentos: D111 y archivo único. Una sola pasada.
- Render §7.3 exacto: título = desc del concepto (si vacía, `<dom>.<sub>.<con>`); en archivos
  partidos se agrega `  — <seg4> `. Líneas opcionales (`Estado`, `Fase`, `Notas`,
  `Dependencias`, `Assets`) omitidas si no hay valor; párrafo de desc omitido si vacío;
  `Origen` siempre (sin `  → <símbolo> ` si no hay símbolo). `Variables` omitida si no hay vars.
  Escape de `|` en celdas de tabla con `\`. Keys en orden alfabético; vars por `(File, Line)`.
  UTF-8, `\n`, sin BOM; cada ficha termina con línea en blanco, `---`, línea en blanco; archivo
  termina en un único `\n`.
- Colisiones: dos rutas iguales o iguales sin distinguir mayúsculas → D016; ruta >200
  caracteres → D112.
- `FindOrphans(root, generated)`: recorre `dicc/` (si no existe, nada) y reporta D103 por cada
  `.md` cuya ruta no esté en `generated`. Solo lectura.
- Tests: golden render; 51 fichas partidas (por código); 51 con una de 4 → D111; D016; D112;
  D103; dos corridas idénticas.

**Resultado (2026-11-30):** implementado y verificado. `internal/index/project.go` +
`project_test.go`. Decisiones fijadas: separador `\n\n---\n\n` y EOF `...\n\n---\n`; título
partido `# <título>  — <seg4>` sin espacio final; D016 uno por ruta posterior citando la primera.
Partición con umbrales strict `>`, D111 si alguna key <5 segmentos, una sola pasada. FindOrphans con
D103 y best effort en errores de I/O. 14 tests verdes; gate `gofmt -l`, build, vet y test limpios.

### Fase 7.1 — corrección post-contratest

**Bug M1 (medio):** `colisiones` ordenaba `intentos` lexicográficamente antes de elegir la primera
ruta por fold, por lo que el D016 citaba la ruta lexicográficamente menor y reportaba como
colisionada a la primera generada. El mapa, en cambio, conserva el primer contenido generado.

- Fix: `colisiones` recorre `intentos` en orden de generación (sin `sort.Strings`); la primera
  ruta vista por fold es la referencia citada. El orden de generación ya es determinista.
- Regresiones: `TestProjectD016PrimeraGenerada` (AAA `x` + BBB `X` → D016 en `X.md` citando
  `x.md`, mapa conserva AAA en `x.md`) y assertions de ubicación/cita en el cluster `X,X,x`.
- Ambigüedades decididas (se mantienen y documentan): duplicado exacto que se cita a sí mismo;
  `p=nil`/`t=nil`; keys manuales <4 segmentos; D112 en runas; conteo de líneas según EOF; errores
  de I/O en FindOrphans; `.md` case-sensitive y symlinks; `dicc` symlink a directorio; `ToLower`
  vs `EqualFold`; `Key.Assets` vs `p.Assets`; D109 externo; `p.Vars` desordenado (invariante de
  Aggregate).

**Resultado (2026-12-01):** bug M1 corregido; `TestProjCT` completo verde en
`/tmp/dicc-contratest-f7` (20 tests / 30 entradas); gate del repo limpio.

## Paso 8 — Pipeline + arnés de errores

Archivo: `internal/index/pipeline.go`, `testdata/errores/`.

- `Options{NoCache bool}`. `Load` ejecuta etapas 1–4 (hooks de cache no-op hasta el paso 10);
  `Check` ejecuta 1–8, ordena con `SortDiagnostics` y devuelve resultado con `Project`,
  `Taxonomy` y `Generated` para la CLI.
- Arnés: una carpeta por caso, `D001…D018` (D011 en `D011-ausente` y `D011-vacio`) y
  `D101…D112`; `expected.txt` con las líneas exactas de `Check(root, Options{NoCache:true})`,
  sin pistas ni resumen. Cada fixture dispara solo su diagnóstico. Excepciones: D111 y D112
  construidos por código; D103 con `dicc/huerfano.md`; D110 se agrega en el paso 10 con
  `.dicc-cache/model.json` corrupto y cache habilitado. Todo fixture se copia a `t.TempDir()`.
- Gate: los 29 fixtures del paso 8 + D111/D112 dan expected exacto.

**Resultado (2026-12-01):** implementado y verificado. `internal/index/pipeline.go` +
`pipeline_test.go` + `testdata/errores/`. En el paso 8 quedan **28 carpetas**
(`D001–D010`, `D011-ausente`, `D011-vacio`, `D012–D018`, `D101–D109`) con `expected.txt`,
más **D111 y D112 construidos por código** = 30 casos; **D110 se difiere al paso 10** (carpeta +
cache habilitado) para completar 31. `TestErrores` corre 28 subtests + D111/D112; además tests de
gates, combinación de etapas, no-escritura, root inválido y determinismo. Gate:
`gofmt -l`, `go build`, `go vet` y `go test -count=1` limpios.

## Paso 9 — CLI base + golden

Archivos: `internal/cli/cli.go`, `init.go`, `check.go`, `index.go`; `testdata/ok/` y
`testdata/ok/expected/`.

- `Run(args []string, stdout, stderr io.Writer) int`. Parser propio de flags: antes o después de
  posicionales; `--root <dir>` y `--root=<dir>`; flags desconocidos, incompatibles o cantidad
  errónea de posicionales → uso en stderr + exit 2.
- `init`: esqueleto exacto de §9.3; crea si falta (`dicc.toml creado en <ruta>`); si existe no
  lo toca (`dicc.toml ya existe en <ruta>, no se modificó`); exit 0; `--root` inválido → 2.
- `check`: ejecuta `Check`, imprime diagnósticos con pistas y resumen `<e> errores,
  <w> warnings`; exit 1 si hay errores.
- `index`: idem; sin errores escribe §7.6 (MkdirAll 0755; no tocar si el contenido es idéntico;
  si no, temp en el mismo directorio + rename, 0644; nunca borrar) e imprime
  `dicc/: <w> escritos, <u> sin cambios`; con errores no escribe y sale 1.
- Formato de impresión §5.4: `<archivo>[:<línea>]: <severidad> <código>: <mensaje>`; se omite
  `:<línea>` si Line=0 y el prefijo de archivo si File está vacío; pistas indentadas dos
  espacios debajo.
- `testdata/ok/`: `go.mod`, `dicc.toml` (2 dominios, 3 subdominios, 4 conceptos), ~15 keys con
  todas las directivas (asset con `//go:embed`, método con receptor, `const (` agrupado, campo
  de struct, directivas apiladas). Golden `expected/` = árbol generado.
- Tests de integración: `init` crea y no modifica; `check` tras `init` sin código → 0;
  golden de `index`; `TestIndexNoBorra`; `TestIndexIdempotente`.

**Resultado (2026-12-01):** implementado y verificado. `internal/cli/{cli,init,check,index}.go`
+ `cli_test.go` + `testdata/ok/` (2 dominios, 3 subdominios, 4 conceptos, 15 keys) y golden de
4 archivos. Gate: `gofmt -l internal cmd`, `go build ./...`, `go vet ./...` y
`go test ./... -count=1` limpios.

### Fase 9.1 — resolución de riesgos post-contratest

**Contratest:** 23 tests en `/tmp/dicc-contratest-f9` sin bugs confirmados; informe en
`doc/test/dicc-contratest/dicc-contratest-f9/CLI_CONTRATEST.md`.

- Root symlink: `validateRoot` y `ScanFiles` usan `os.Lstat` y rechazan el root final si es
  symlink (exit 2); un root con symlinks intermedios y directorio real final sigue válido.
- `init`: usa `os.Lstat`; cualquier entrada existente (archivo, directorio o symlink, incluso
  roto) cuenta como “ya existe”, exit 0, sin seguir el symlink. La creación usa
  `O_CREATE|O_EXCL` y elimina el archivo si la escritura falla.
- Pruebas permanentes: `internal/cli/cli_regression_test.go` y
  `internal/index/scan_regression_test.go`.
- Decisiones que no cambian: flags antes del comando → exit 2; `dicc/` con symlinks internos se
  documenta; archivo generado idéntico conserva su modo; error de escritura en `index` puede
  dejar archivos previos; D110/cache siguen para el paso 10.

### Fase 9.2 — corrección del bypass de root symlink

**Bugs A1/A2:** `os.Lstat` sin normalizar resolvía el symlink final en `link/`, `link/.`, `link//`,
`link/./`, y permitía `link/..` (el root efectivo pasaba a ser el padre del destino).

- Fix: `normalizeRoot` y `ScanFiles` rechazan root vacío y cualquier componente `..`; normalizan
  con `filepath.Clean`; aplican `os.Lstat(clean)`; rechazan symlink final o no-directorio; `Run`
  usa la ruta limpia en `init`/`check`/`index` y `ScanFiles` recorre la ruta limpia.
- Pruebas permanentes: variantes trailing/dot y `..` en `internal/cli/cli_regression_test.go` y
  `internal/index/scan_regression_test.go`; `Load`/`Check` con root symlink → error; symlink
  intermedio con variantes de barra/punto sigue funcionando.
- Contrattest 9.1: los dos tests de bug (`TestCLI91CTBugRootSymlinkTrailingSlash`,
  `TestCLI91CTBugRootSymlinkDotDot`) pasan; suite completa verde.
- Decisiones que no cambian: se rechaza cualquier `..` en el root (rutas limpias/absolutas);
  symlinks intermedios con directorio final real se aceptan; `dicc/` con symlinks internos no se
  endurece; flags antes del comando → exit 2; D110/cache siguen para el paso 10.

## Paso 10 — Cache

Archivo: `internal/index/cache.go`, `testdata/cache/` y fixture D110.

- Un único `.dicc-cache/model.json`: `{"parser_version":1,"saved_at":<unixnano>,"files":{...}}`;
  `FileModel` incluye `Diagnostics`. Escritura atómica.
- `LoadCache`: ausente → vacío sin diagnóstico; ilegible/JSON inválido → vacío + D110.
- `Lookup(rel, fi, read)`: fresco si `Size`/`MTime` coinciden y `MTime < saved_at - 2s`; si no,
  hash SHA-256; si coincide con `Hash` → fresco y se actualizan `MTime`/`Size`; si no, parsear.
- `Put`, `Prune(present)`, `Save`; un fallo de `Save` nunca hace fallar el comando.
- `parser_version` distinto → descartar todo sin diagnóstico.
- `CachePresent` / `CacheFresh` calculados antes de refrescar (§8.5).
- `--no-cache` solo en `check` e `index`: no lee ni escribe el cache.
- Tests §11.3: `TestCacheInvisible` (mismo hash de `dicc/` con/sin cache), invalida por
  versión/archivos/contenido, mtime sin cambio de contenido, corrupto (D110), conserva D005,
  D010 con cache y `.go` sin cambios.
- Se agrega la carpeta `D110` al arnés de errores.

**Resultado (2026-12-01):** implementado y verificado. `internal/index/cache.go` +
`cache_test.go`, `testdata/cache/proyecto/` y fixture `D110`. Cache único atómico; invalidación por
`parser_version`, conjunto de archivos, contenido y mtime; D110 con reconstrucción; estados
`CachePresent`/`CacheFresh`; diagnósticos del parser conservados; D010 revalidado con cache.
Decisión aplicada: un proyecto sin `.go`, sin cache y sin D110 no crea `.dicc-cache/`.
`--no-cache` no lee ni escribe. Se actualizaron los tests de fase 9 que asumían ausencia de cache.
Gate: `gofmt -l internal cmd`, `go build`, `go vet` y `go test -count=1` limpios.

### Fase 10.1 — stat seguro en `Lookup`

**Riesgo del contratest:** `SavedAt = MinInt64` desbordaba `SavedAt - 2s` y el atajo por stat
devolvía fresco sin hashear. Baja severidad (cache local/manipulado), pero es un edge real.

- Fix: en `Lookup`, el atajo por stat exige `SavedAt > 2s` y `MTime > 0`; si no, va por hash.
  Caches normales no cambian; `saved_at` cero/negativo/MinInt o mtime no positivo fuerzan hash.
- Tests: `TestLookupSavedAtInvalidos` (MinInt64, -1, 0, 1s, 2s, 2s+1, MTime 0/-1, hash incorrecto)
  y `TestCacheSavedAtMinIntReparsea` (cache manipulado con sentinel viejo → reparsea y usa el
  contenido real).
- El resto de los riesgos del contratest (stat confía en size+mtime, hash vacío con stat,
  `saved_at` futuro, symlinks de `.dicc-cache`, umask, Save silencioso, sin locking) se mantienen
  como decisiones/limitaciones documentadas.

**Resultado (2026-12-02):** `Lookup` con stat seguro; tests nuevos; gate limpio.

## Paso 11 — Consultas (parte 1)

Archivos: `query.go`, `ls.go`, `find.go`, `get.go`, `path.go`, `testdata/query/`.

- Operan sobre `Load` (etapas 1–4): no requieren `dicc.toml` ni validan taxonomía. Muestran
  keys con ID válido; las descartadas por D001–D003 no aparecen y de las duplicadas solo la
  ganadora.
- Si `Load` produce algún error: una sola línea en stderr
  `aviso: el código tiene diagnósticos; corré dicc check`. Solo escriben `.dicc-cache/`.
- `ls`: `<ID>\t<file>:<line>\t"<desc>"\t<estado>`; TOON o JSON.
- `find <texto>`: substring case-insensitive en ID y Desc; sin coincidencias → salida vacía,
  exit 0; texto vacío → exit 2.
- `get <key>`: ficha completa; inexistente → exit 1 + stderr `key "<key>" no encontrada`.
- `path <key>`: `<file>:<line>`; inexistente → exit 1.
- Formatos §10: plain con escapes (`\`→`\\`, `"`→`\"`, tab→`\t`); JSON `MarshalIndent` 2
  espacios + `\n` final, `estado` omitido si vacío, sin resultados `[]`; TOON solo `ls`/`find`
  con cabecera `keys[N]{...}` y filas de 5 campos con escapado.
- Tests: `TestLsPlain/JSON/TOON`, `TestToonCincoCampos`, `TestFindMatch/CaseInsensitive/
  Empty`, `TestFlagsDespuesDePosicionales`, `TestGetPlain/JSON/Missing`, `TestPath`,
  `TestQueryGeneratesCache`, `TestQueryReadOnly`.

**Resultado (2026-12-02):** implementado y verificado. `internal/index/query.go` +
`internal/cli/{ls,find,get,path}.go`; dispatch/flags en `cli.go`; `testdata/query/proyecto/`.
Tests de formatos y CLI: plain/JSON/TOON, escapes, búsqueda case-insensitive, get/path, aviso por
diagnósticos, cache generado, read-only, flags inválidos, root inválido y salidas vacías.
Decisiones: `path` sin key usa el mismo mensaje que `get`; `find ""` → usage/exit 2; formatos
repetidos iguales son idempotentes y mezclados son exit 2; las consultas crean/refrescan cache
pero no escriben `dicc/` ni `dicc.toml`; JSON vacío `[]`, TOON N=0 solo header; `get --plain` omite
líneas sin valor. `TestFlagsYRoot` se actualizó (`keys` en lugar de `ls` como no implementado).
Gate: `gofmt -l internal cmd`, `go build`, `go vet` y `go test -count=1` limpios.

### Fase 11.1 — escapes de paths con newline/tab/CR (issue 11.1)

**Origen:** riesgo #17 del contratest fase 11; `issues.md` [11.1]. El único campo real que puede
contener newline es `Origin.File` (un nombre de archivo de Unix); `estado` y el resto de las
directivas vienen de una sola línea de comentario.

- `internal/index/query.go`: `EscapePath` escapa `\`→`\\`, tab→`\t`, newline→`\n` y CR→`\r`.
  Se aplica al campo de archivo de `FormatLS`, `FormatFind`, `FormatGet` (Origen),
  `FormatPath`, `FormatKeysPlain` y `FormatKeysTree`. `quotedEscaper` agrega newline y CR para
  TOON y `desc`; el campo `file` de TOON queda quoted si tiene controles.
- `internal/cli/check.go`: `formatDiagnostic` escapa `d.File` con `index.EscapePath` y sanitiza
  newline/CR de la línea final (para paths que aparezcan dentro del mensaje, p. ej. D007).
  CR y LF se escapan por separado: un CRLF se preserva como `\r\n`.
- JSON no cambia: `encoding/json` ya escapa controles.
- Tests: `TestEscapePath`, `TestFormatPathsEscapanControles`, `TestFormatTOONPathConNewline`,
  `TestFormatDiagnosticEscapaControlesEnLinea` y, por integración, `TestQueryPathsConNewline`,
  `TestQueryPathsConTabYBackslash`, `TestDiagnosticPathConNewline` y
  `TestDiagnosticMensajeConPathNewline` (LF/CR/CRLF).
- README e `issues.md` actualizados; [11.1] queda resuelto.

**Resultado (2026-12-03):** implementado y verificado. `go test ./... -count=1` verde; paths
normales byte a byte idénticos; los paths con newline/tab/CR quedan en una sola línea con los
escapes documentados.

## Paso 12 — Consultas (parte 2)

Archivos: `keys.go`, `status.go`, resto de `testdata/query/`.

- `keys`: ID y origen sin `desc`; no lee `dicc.toml`; sin claves → exit 0, salida vacía y
  stderr `no se encontraron claves //dicc:key`. `--tree` imprime árbol de prefijos (2 espacios
  por nivel, hermanos alfabéticos; el nodo que es key lleva `   <file>:<line> `).
- `status`: solo lectura; ejecuta `Check` y compara `dicc/` contra `Project`; funciona sin
  `dicc.toml`. Estados en orden de precedencia:
  1 `SIN CONFIGURAR`, 2 `CÓDIGO SUELTO`, 3 `CON ERRORES`, 4 `TAXONOMÍA SOLA`,
  5 `LISTO PARA INDEXAR`, 6 `DESACTUALIZADO`, 7 `OPERATIVO` (exits 1/1/1/1/0/0/0).
  - "Directivas" = suma de `FileModel.Directives`.
  - `.md` huérfanos no causan `DESACTUALIZADO` (cuentan como warning D103).
  - `validacion` `n/a` (plain) / `null` (JSON) en estados 1–2.
  - `--json` sin `omitempty` en ningún campo.
  - Plain con `✅/❌`, porcentaje redondeado mitad hacia arriba (0% si no hay archivos),
    `assets` = rutas distintas, `archivos_md` recursivo; línea `Sugerencia:` si no es
    `OPERATIVO`.
- Tests: los 7 estados y exits; `TestStatusCodigoSuelto` cubre precedencia sobre `CON ERRORES`;
  `TestStatusJSON`; `TestStatusRootInvalido`; `TestKeysPlain/Tree/JSON/Empty/NoTaxonomy`.

**Resultado (2026-12-03):** implementado y verificado. `internal/cli/{keys,status}.go`, formatos de
keys en `internal/index/query.go`, flags/dispatch y helper de aviso; `issues.md` con el pendiente
[11.1] (newlines en plain/TOON). Tests: keys plain/JSON/tree (sufijo de dos espacios), vacío,
key-con-hijos, flags inválidas, warning+cache; status de los 7 estados, JSON sin omitempty con
`validacion:null` en 1–2, layout plain exacto, huérfanos D103, root/flags, no-escritura y cache
corrupto. Decisiones: `keys`/`status` rechazan `--plain`; `keys --tree --json` → exit 2.
Gate: `gofmt -l internal cmd`, build, vet y test limpios.

### Fase 12.1 — status propaga errores de I/O

**Bugs M1/M2:** `status` convertía errores de I/O en DESACTUALIZADO/exit 0.

- `countMD` devuelve `(int, error)`: error de `Stat` distinto de ausencia o error de `WalkDir`
  → stderr + exit 2. `dicc/` ausente → `0, nil`; si es archivo y no hay generados → `0, nil`;
  con generados, el `ReadFile` da ENOTDIR → exit 2.
- Comparación de generados: `IsNotExist` → DESACTUALIZADO; cualquier otro error de `ReadFile`
  (EACCES/EISDIR) → stderr + exit 2.
- Regresiones: generado con `chmod 000`, subdirectorio de `dicc/` con `chmod 000`, generado como
  directorio, y ausente que sigue siendo DESACTUALIZADO (tests con skip si `euid==0`).
- Contrattest 12: `TestKeyStatusCTBugStatusIOGenerado` y `...IODiccSubdir` pasan.

**Resultado (2026-12-03):** M1/M2 corregidos; suite completa verde; contrattest f12 verde.

## Paso 13 — Entrypoint

Archivo: `cmd/dicc/main.go`: solo `os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))`.
Smoke manual sobre un proyecto temporal (init → check → index → status → consultas).

**Resultado (2026-12-03):** implementado y verificado. `go run ./cmd/dicc` en un proyecto temporal
ejecutó init (ya existente), check 0/0, index (`1 escritos`), status OPERATIVO, `keys --tree`,
`ls --toon`, `get`, `path`; generó `.dicc-cache/` y `dicc/`. Se agregó además
`cmd/dicc/main_test.go`, que compila el binario real y cubre exit codes, streams, root inválido,
flujo init/check/index/status/queries, JSON y aviso por diagnósticos.

## Paso 14 — README

`README.md` con todo lo exigido en §15: qué es y qué problema resuelve; instalación
(`go install ./cmd/dicc`); flujo de arranque; formato de `dicc.toml` con ejemplo; gramática de
la key y lista de directivas; diagnósticos D001–D018 y D101–D112 (D011 en dos variantes);
comandos de consulta con ejemplos y formatos; sección "Instrucción para IA" (§10.5); nota sobre
`.dicc-cache/` (transparente, borrable, va en `.gitignore`).

**Resultado (2026-12-03):** README.md creado con todas las secciones requeridas, incluida la
instrucción para IA exacta y la nota de cache/.gitignore. Cierre: sección “Ejemplos de consulta”
con salidas ilustrativas, aclaración de que `--plain` solo aplica a ls/find/get, y corrección del
typo `accepta`→`acepta`. El bloque “Instrucción para IA” quedó verificado byte a byte contra §10.5;
tablas con 19 filas de error (D011 A/B) y 12 warnings; gate verde. **Fase 14.1:** alineados los
placeholders de D007/D008/D009/D013/D101/D102/D107 a §5.2/§5.3; el ejemplo de `dicc.toml` usa
`archivo = "batalla"` (sin D109); se documentaron escapes plain, quoting/estado vacío en TOON,
campos/omitempty de get JSON, layout/sugerencias de status y su JSON de 9 campos con
`validacion:null` en estados 1–2. El ejemplo del README se verificó con el binario: `0 errores,
0 warnings` e `index` correcto.

## Verificación final global (checklist §13)

- `go build ./...`, `go vet ./...`, `go test ./...`.
- `init` en directorio vacío; segunda corrida no modifica.
- `check` tras `init` sin código → 0; sin toml → un D011-A; tomllib vacío con claves → un
  D011-B; nunca N D013.
- `check` en `testdata/ok/` → 0.
- 30 códigos (31 casos, D011 en dos variantes) con test.
- Cache invisible, diagnósticos cacheados, mtime.
- Consultas en todos los formatos; `keys`/`ls`/`status` sin toml; `status` distingue 7
  estados; solo escriben `.dicc-cache/`.
- Sin dependencias externas salvo el parser TOML; `index` nunca borra; sin timestamps;
  README completo.

---

## Riesgos

1. **Asociación AST con contención (paso 3):** la parte más delicada; requiere índice de rangos
   de declaraciones y prueba explícita de directivas apiladas dentro de funciones. Mitigación:
   tests de asociación tempranos antes de avanzar.
2. **29 fixtures de error (paso 8):** mecánicos pero voluminosos; cada uno debe disparar solo
   su diagnóstico y comparar `expected.txt` exacto. Mitigación: helper de arnés genérico.
3. **Golden (pasos 7 y 9):** §7.3 queda congelado byte a byte; cualquier desvío rompe el
   golden. Mitigación: generar el golden desde la implementación y revisarlo contra la spec.
4. **Dependencia TOML:** requiere descarga del proxy (disponible, no cacheada). Mitigación:
   `go mod download` en el setup.
5. **Ambigüedades:** se resolvieron con las interpretaciones de arriba; si en ejecución
   aparece una contradicción real con la spec, se frena y se consulta.
6. **Cache e invariante byte a byte:** el cache debe incluir diagnósticos y excluir todo lo que
   dependa del disco; `TestCacheInvisible` es la red de seguridad.

## Fuera de alcance (restricciones §14)

- Sin `init --scan`, `fix --auto`, `index --all`, `watch`, `server`, `web/`.
- No leer markdown preexistente como fuente; no sanitizar segmentos; no borrar nada; sin
  diff línea a línea; sin librerías de markdown; `Diagnostic.Fix` vacío; `check`/`index` no
  auto-crean `dicc.toml`; cada código lo emite una sola etapa; parseo con `go/parser`.
