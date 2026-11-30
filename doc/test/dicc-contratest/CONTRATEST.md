# Contratest adversarial — dicc v5, fase 3 (parser)

Copia de trabajo: `/tmp/dicc-contratest` (repositorio original intacto).
Fecha: 2026-11-30.

## 1. Resumen

Comandos ejecutados:

```
rm -rf /tmp/dicc-contratest && cp -a /home/josue/Documents/Programacion/dicc /tmp/dicc-contratest
cd /tmp/dicc-contratest
go build ./... && go vet ./... && go test ./...      # gate base: ok
go test ./internal/index -run 'TestContratest' -v     # contratest
go test ./internal/index -run 'TestContratest' -skip 'Bug'   # ok
go test ./... -v
```

- Tests de contratest: **35** funciones (`contratest_test.go` 28 + `contratest_hallazgos_test.go` 7), con **87 subtests** en total.
- `TestContratest` completo: **35 tests, 6 FAIL** (los 6 tests de bugs intencionados); los 81 restantes pasan.
- Excluyendo `Bug`: `ok dicc/internal/index`.
- Gate base previo: `ok dicc/internal/index`.
- `go vet ./...`: limpio.
- No se modificó producción; solo se agregaron los dos archivos de test en la copia.

Hallazgos: **4 bugs reales** (2 medios, 2 bajos), todos reproducibles con test mínimo y dejados fallando en la copia. El resto de la matriz A–L y los focos obligatorios pasan.

## 2. Hallazgos por severidad

### Medio

#### M1. `//go:embed` matchea prefijos que no son la directiva

- Spec: §3.4 — Embedded es true si hay una línea `//go:embed` cuyo patrón cubre el asset.
- Fixture: `/tmp/dicc-contratest/internal/index/contratest_hallazgos_test.go` → `TestContratestBugEmbedPrefix`.
```go
package main

//go:embedded static
var _ = 0

//dicc:key DOM.SUB.CORE.A
//dicc:desc Descripcion larga
//dicc:asset static/x.bin
func F() {}
```
- Esperado: `D105` en la línea de `asset`; `Asset.Embedded=false` (no existe una línea `//go:embed`).
- Real: sin diagnósticos; `Asset.Embedded=true`. `strings.HasPrefix(text, "//go:embed")` acepta `//go:embedded`; `rest = "ded static"` genera los patrones falsos `ded` y `static`, y `static` cubre `static/x.bin`.
- Variante `TestContratestBugEmbedPrefixExacto`: `//go:embedx ded` + `//dicc:asset ded` → también `Embedded=true`.
- Repro: `go test ./internal/index -run TestContratestBugEmbedPrefix -v`
- Evidencia externa: la stdlib de Go 1.27 (`go/ast.ParseDirective`) rechaza `//go:embedded` porque `Name != "embed"`.
- Fix sugerido: exigir límite de directiva después de `//go:embed` (espacio, tab o fin de línea), o usar `ast.ParseDirective` y validar `Tool=="go" && Name=="embed"`.

#### M2. `//go:embed .` no cubre los assets de un archivo en la raíz

- Spec: §3.4 — el patrón cubre el asset si “es un directorio que la contiene”.
- Fixture: `TestContratestBugEmbedDot`.
```go
package main

//go:embed .
var _ = 0

//dicc:key DOM.SUB.CORE.A
//dicc:desc Descripcion larga
//dicc:asset static/x.bin
func F() {}
```
- Esperado: `Embedded=true`, sin `D105` (`.` es el directorio actual y contiene `static/x.bin`).
- Real: `D105`; `Embedded=false`. El patrón se limpia a `"."`, y `matchEmbed` solo prueba prefijo `"./"`, que nunca matchea `static/x.bin`.
- Variante `TestContratestBugEmbedDotSlash`: `//go:embed ./` con asset `x.bin` → también `D105` (falso).
- Control `TestContratestEmbedDotSubdir`: el mismo `//go:embed .` en `sub/a.go` **sí** cubre `sub/x.bin` (correcto), por lo que el bug es específico del archivo en la raíz.
- Repro: `go test ./internal/index -run TestContratestBugEmbedDot -v`
- Fix sugerido: en `matchEmbed`, si el patrón es un directorio literal `"."`, cubrir cualquier asset relativo no vacío que no empiece por `../`.

### Bajo

#### B1. Receptor parentizado produce `Symbol=".M"`

- Spec: §3.3.3 — métodos `Receptor.Nombre`.
- Fixture: `TestContratestBugRecvParen`.
```go
package main

type T struct{}

//dicc:key DOM.SUB.CORE.M
//dicc:desc Descripcion larga
func (t (T)) M() {}
```
- Esperado: `Origin.Symbol="T.M"`, sin `D006`.
- Real: `Origin.Symbol=".M"`. `recvTypeName` no desenvuelve `*ast.ParenExpr`.
- Repro: `go test ./internal/index -run TestContratestBugRecvParen -v`
- Fix sugerido: agregar `case *ast.ParenExpr: return recvTypeName(t.X)` en `recvTypeName`.

#### B2. Un elemento embebido de interface se asocia como si fuera un método

- Spec: §3.3.3 — la declaración asociada puede ser “un método de interface”; un tipo embebido no es un método.
- Fixture: `TestContratestBugIfaceEmbedded`.
```go
package main

type Other interface{}

type I interface {
	//dicc:key DOM.SUB.CORE.E
	//dicc:desc Descripcion larga
	Other
}
```
- Esperado: `D006` (no hay método), `Origin.Symbol=""`, `Origin.Line` = línea de la directiva.
- Real: sin `D006`; `Origin.Symbol="Other"` (y `Origin.Line` = línea de `Other`). `fieldName` devuelve el nombre del tipo embebido.
- Repro: `go test ./internal/index -run TestContratestBugIfaceEmbedded -v`
- Fix sugerido: registrar nodos de interface solo para métodos (por ejemplo `len(f.Names) > 0` o `f.Type` de tipo `*ast.FuncType`), no para tipos embebidos ni términos de unión.

## 3. Ambigüedades de la spec (no bugs confirmados)

Sondas en `TestContratestSondas`; comportamiento real documentado:

1. **Desempate de asociación en declaraciones de una línea (§3.3.3).**
   - `type S struct{ X int }` → `Origin.Symbol="S.X"` (no `"S"`).
   - `type I interface{ M() }` → `Origin.Symbol="M"` (no `"I"`).
   - `const (A = 1)` → `Origin.Symbol="A"`.
   `associated` elige el nodo de menor span en la línea. La spec no define qué elemento mand cuando GenDecl/spec/campo/método empiezan en la misma línea. Requiere decisión de spec (¿prioridad GenDecl > spec > campo/método, o mayor span?).
2. **`var` sin key vigente y sin declaración asociada (§3.3.3 vs §3.3.5).**
   `//dicc:var x Desc` al final del archivo → solo `D014`. La condición de `D006` (grupo con `var` y sin declaración asociada) y la de `D014` (sin key vigente) se cumplen a la vez; el código resuelve el padre antes y retorna solo `D014`. ¿Deben emitirse `D006` y `D014`?
3. **`estado`/`fase` vacíos (§3.2).**
   `//dicc:estado` → `D005` y **no** marca `seenEstado`; un `//dicc:estado hecho` posterior sí se aplica. ¿Un `estado` vacío cuenta como la directiva no repetible?
4. **`//dicc:key` sin argumento (§3.2).**
   `//dicc:key` + `//dicc:desc ...` → solo `D005`, 0 keys; el grupo se descarta completo (la `desc` no se reporta como `D014`). La spec fija el descarte total solo para key inválida por gramática (D001/D003/D002), no para falta de argumento.
5. **`Asset.Origin.Symbol` (§2.1/§3.4).**
   La decisión fija cubre `Origin.Line` (línea de la directiva), pero el modelo también rellena `Symbol` con el símbolo asociado. La spec no define el `Symbol` de un asset.
6. **`//line` (§2.1/§5.3).**
   Con `//line foo.go:100`, `Origin.Line` y los diagnósticos usan la línea ajustada (102), no la física (6). La spec no menciona `//line`.
7. **Identificador blank.**
   `var _ = 0` bajo una key → `Origin.Symbol="_"`, sin `D006`. La spec dice “Nombre”; no aclara el blank identifier.

## 4. Limitación conocida (decisión fijada)

`//go:embed` con comillas y espacios internos no se parsea: `//go:embed "my file.txt"` se parte en `"my` y `file.txt"` y el asset `my file.txt` queda `Embedded=false` → `D105`. Es la limitación mínima de `strings.Fields` admitida por las decisiones fijadas. La stdlib ya ofrece `ast.ParseDirective`/`ParseArgs` si se quiere soporte completo.

## 5. Casos que pasaron (evidencia)

- **Matriz obligatoria A–L**: 12/12 tests pasan (`TestContratestA_Tab` … `TestContratestL_D018`). Ajuste: en A el fixture literal tiene la directiva en línea 2 y el test la afirma; con línea en blanco la directiva queda en 3. §5.3 manda la línea de la directiva.
- **Gramática**: 64 runas OK, 65 → D003; segmento vacío/punto final → D001; primer carácter dígito/`-`/`_`/unicode → D001; `-`/`_` internos OK; `con`, `PRN`, `com1`, `LPT9` → D001; `com10` OK; orden D001→D003→D002.
- **Grupo con key inválida**: se descarta todo (D001 único, Directives=7, 0 keys/vars/assets).
- **Prefijos/comentarios**: `// dicc:` y `/*dicc:*/` ignorados; Directives cuenta solo líneas `//dicc:`.
- **Falta de argumento**: D005 para key/estado/fase/nota/deps/asset/var; `desc` vacía → D101.
- **Repetibles**: notas y deps múltiples, assets múltiples; D015 y primera conservada para desc/estado/fase/key.
- **D107**: `estado finished` se conserva tal cual.
- **Asociación**: función, métodos valor/puntero/genérico, GenDecl de una spec, spec en paréntesis, campo de struct, campo embebido (`E.T`), interface, import (D006), línea en blanco (D006), directivas apiladas, contención de key más interna, vars implícitas/explícitas, KeyID inexistente sin D017, KeyID inválido (D001/D003/D002, var descartada), var sin nombre (D005).
- **Assets**: exacto, glob, directorio, `all:`, múltiples patrones y múltiples líneas, `path.Clean`, subdirectorio, absoluta, `../`, D105 en línea de directiva; **el parser no toca el disco** (`TestContratestAssetSinDisco` borra el asset y el modelo es idéntico).
- **Determinismo**: dos `ParseFile` sobre el mismo archivo → `reflect.DeepEqual` idéntico.
- **D018**: `func {` → solo D018, Directives=0, 0 keys/vars/assets, Hash/Size/MTime set, File=`a.go`, Line != 0; con directivas previas también 0.
- **Robustez**: vacío, solo package, CRLF, BOM, 5000 directivas, 1 MiB de desc, `//go:embed` malformado, `//line` — sin panic.
- **ScanFiles**: sin cambios (los tests originales pasan).

## 6. Tests dejados en la copia

- `/tmp/dicc-contratest/internal/index/contratest_test.go` — matriz A–L, focos §3.1–3.5, sondas de ambigüedad.
- `/tmp/dicc-contratest/internal/index/contratest_hallazgos_test.go` — 7 tests de regresión de los 4 bugs (6 fallan; `TestContratestEmbedDotSubdir` es el control que pasa).
