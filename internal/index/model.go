package index

// Origin describe dónde nace un elemento: archivo relativo a la raíz,
// símbolo Go asociado y línea de ese símbolo (o de la directiva si no hay símbolo).
type Origin struct {
	File   string
	Symbol string
	Line   int
}

// Key es una ficha declarada con //dicc:key.
type Key struct {
	ID     string
	Desc   string
	Estado string
	Fase   string
	Notas  []string
	Deps   []string
	Assets []string
	Origin Origin
}

// Var es una variable declarada con //dicc:var.
type Var struct {
	KeyID  string
	Name   string
	Desc   string
	Origin Origin
}

// Asset es un archivo referenciado con //dicc:asset.
type Asset struct {
	Path     string
	KeyID    string
	Embedded bool
	Origin   Origin
}

// FileModel es el resultado cacheable de parsear un archivo .go.
type FileModel struct {
	Path        string
	Hash        string
	MTime       int64
	Size        int64
	Directives  int
	Keys        []Key
	Vars        []Var
	Assets      []Asset
	Diagnostics []Diagnostic
}

// ProjectModel agrega todos los archivos parseados.
type ProjectModel struct {
	Files  map[string]*FileModel
	Keys   map[string]*Key
	Vars   []Var
	Assets []Asset
}

var EstadosValidos = []string{"pendiente", "en_progreso", "hecho", "deprecado"}
