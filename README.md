# dicc

`dicc` is a Go CLI that keeps a validated domain dictionary next to the code.

Terms are declared with `//dicc:*` comments attached to Go declarations. A
`dicc.toml` file defines the allowed vocabulary (domain → subdomain → concept),
and `dicc index` projects the result as Markdown documentation. Queries such as
`dicc find` and `dicc get` read the code directly, so they work without loading
the whole dictionary into context.

## Requirements

- Go 1.22 or newer.
- No external services. The only third-party dependency is
  `github.com/BurntSushi/toml`.

## Clone

```sh
git clone <repository-url>
cd dicc
```

## Installation

The CLI entrypoint (`cmd/dicc/main.go`) is not implemented yet. The command
implementations live in `internal/cli` and the full test suite runs with:

```sh
go mod download
go test ./...
```

Once the entrypoint lands, build or install the binary with:

```sh
go build -o dicc ./cmd/dicc
# or
go install ./cmd/dicc
```

## How it works

1. **Scan** — collects `*.go` files, skipping tests, `vendor`, `testdata`,
   `node_modules`, dotted/underscored directories and the generated `dicc/`
   directory.
2. **Parse** — reads `//dicc:*` directives with `go/parser` and associates each
   block with the following declaration (function, method, type, const, var,
   struct field or interface method).
3. **Aggregate and validate** — merges per-file models, checks dependencies,
   duplicates and cycles, and validates keys against `dicc.toml`.
4. **Project** — renders one Markdown file per concept under
   `dicc/<domain>/<subdomain>/`.
5. **Cache** — stores the parsed model in `.dicc-cache/` to make repeat runs
   incremental.

Invariants:

- Running `dicc index` with and without cache produces byte-identical output.
- If there is any error diagnostic, `index` writes nothing.
- `dicc` never deletes files or directories, not even its own output.
- Generated files contain no timestamps.

## Configuration: `dicc.toml`

The file declares three levels: domain, subdomain and concept. Every
`//dicc:key` must belong to a declared concept.

```toml
[CLI]
desc = "Command-line interface"

[CLI.menu]
desc = "Menu screens"

[CLI.menu.hubBattle]
desc = "Main battle menu"
archivo = "hubBattle"   # optional: output file base name
max_fichas = 30         # optional: split threshold
max_lineas = 500        # optional: split threshold
```

When a concept exceeds 50 entries or 800 lines (or its `max_fichas` /
`max_lineas`), its output is split into one file per fourth key segment,
provided every key has at least five segments.

## Keys and directives

A key has at least four dot-separated segments:

```
DOM.SUB.CONCEPT.NAME
```

Each segment matches `^[A-Za-z][A-Za-z0-9_-]*$`, is at most 64 characters long
and must not be a reserved Windows name (`CON`, `PRN`, `AUX`, `NUL`, `COM1`–`COM9`,
`LPT1`–`LPT9`).

Directives are comment lines that start exactly with `//dicc:`:

| Directive | Effect |
| --- | --- |
| `//dicc:key <KeyID>` | Opens a key block (one per group). |
| `//dicc:desc <text>` | Key description. |
| `//dicc:var [<KeyID>] <name> [<text>]` | Adds a variable, optionally for another key. |
| `//dicc:estado <value>` | Lifecycle state: `pendiente`, `en_progreso`, `hecho`, `deprecado`. |
| `//dicc:nota <text>` | Adds a note. |
| `//dicc:deps <A>, <B>, ...` | Adds dependencies. |
| `//dicc:fase <value>` | Free-form phase. |
| `//dicc:asset <path>` | Adds an asset; must be covered by `//go:embed`. |

Example:

```go
//dicc:key CLI.menu.hubBattle.START
//dicc:desc Starts the battle from the main menu
//dicc:estado hecho
func StartBattle() {}
```

## Commands

```text
dicc init   [--root <dir>]
dicc check  [--no-cache] [--root <dir>]
dicc index  [--no-cache] [--root <dir>]
dicc ls     [--json|--toon|--plain] [--root <dir>]
dicc find   <text> [--json|--toon|--plain] [--root <dir>]
dicc get    <key>  [--json|--plain] [--root <dir>]
dicc path   <key>  [--root <dir>]
```

These commands are implemented in `internal/cli` but are not yet exposed by a
binary. `keys` and `status` are planned.

| Command | Description |
| --- | --- |
| `init` | Creates a commented `dicc.toml` skeleton. Idempotent. |
| `check` | Validates the project and reports diagnostics. |
| `index` | Runs `check` and, if there are no errors, writes `dicc/`. |
| `ls` | Lists all keys: `id`, `file:line`, description and state. |
| `find <text>` | Case-insensitive substring search over key IDs and descriptions. |
| `get <key>` | Shows the full entry: notes, dependencies, assets and variables. |
| `path <key>` | Prints only `file:line`. |

Output formats: `--plain` (default), `--json`, and `--toon` for `ls` and `find`
only. Query commands are read-only and only write `.dicc-cache/`.

Exit codes:

| Code | Meaning |
| --- | --- |
| `0` | Success. |
| `1` | Negative result: validation errors or key not found. |
| `2` | Bad usage, missing `--root` directory, or I/O error. |

## Diagnostics

`check` reports errors `D001`–`D018` and warnings `D101`–`D112`, each with
`file:line`, a message and, where applicable, a hint. Errors block `index`;
warnings do not. The complete list lives in the project specification
(`Plan de desarrollo de dicc.md`).

## Cache

`.dicc-cache/` holds an incremental model of parsed files. It is transparent
(it never changes `index` output), safe to delete at any time and should not be
committed. Add it to `.gitignore`:

```gitignore
.dicc-cache/
```

## Project layout

```text
cmd/dicc/          CLI entrypoint (pending)
internal/index/    scan, parser, taxonomy, aggregation, validation, projection, cache, queries
internal/cli/      command implementations and argument parsing
testdata/          golden files and one fixture per diagnostic
doc/test/          contract tests
```

## Development

```sh
go build ./...
go vet ./...
go test ./...
```

## Using dicc with an AI assistant

```text
This project uses `dicc` as a domain dictionary.

Before assuming what a domain term means:
- dicc find <term>  -> matching keys with their code location.
- dicc get <key>    -> full entry for a key.
- dicc path <key>   -> only file:line.
- dicc ls --toon     -> compact listing of the whole dictionary.

Query commands are read-only and avoid loading the entire dictionary into
context. Prefer querying over inferring.
```
