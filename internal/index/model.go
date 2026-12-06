package index

// Origin describe dónde nace un elemento: archivo relativo a la raíz,
// símbolo Go asociado y línea de ese símbolo (o de la directiva si no hay símbolo).
type Origin struct {
	File   string `json:"file,omitempty"`
	Symbol string `json:"symbol,omitempty"`
	Line   int    `json:"line,omitempty"`
}

// Key es una ficha declarada con //dicc:key.
type Key struct {
	ID     string   `json:"id"`
	Desc   string   `json:"desc,omitempty"`
	Estado string   `json:"estado,omitempty"`
	Fase   string   `json:"fase,omitempty"`
	Notas  []string `json:"notas,omitempty"`
	Deps   []string `json:"deps,omitempty"`
	Assets []string `json:"assets,omitempty"`
	Origin Origin   `json:"origin"`
}

// Var es una variable declarada con //dicc:var.
type Var struct {
	KeyID  string `json:"key_id"`
	Name   string `json:"name"`
	Desc   string `json:"desc,omitempty"`
	Origin Origin `json:"origin"`
}

// Asset es un archivo referenciado con //dicc:asset.
type Asset struct {
	Path     string `json:"path"`
	KeyID    string `json:"key_id"`
	Embedded bool   `json:"embedded,omitempty"`
	Origin   Origin `json:"origin"`
}

// FileModel es el resultado cacheable de parsear un archivo .go.
type FileModel struct {
	Path        string       `json:"path"`
	Hash        string       `json:"hash"`
	MTime       int64        `json:"mtime"`
	Size        int64        `json:"size"`
	Directives  int          `json:"directives,omitempty"`
	Keys        []Key        `json:"keys,omitempty"`
	Vars        []Var        `json:"vars,omitempty"`
	Assets      []Asset      `json:"assets,omitempty"`
	Diagnostics []Diagnostic `json:"diagnostics,omitempty"`
}

// ProjectModel agrega todos los archivos parseados.
type ProjectModel struct {
	Files  map[string]*FileModel
	Keys   map[string]*Key
	Vars   []Var
	Assets []Asset
}

var EstadosValidos = []string{"pendiente", "en_progreso", "hecho", "deprecado"}
