package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/aj130142/Dicc_yourProyect/internal/index"
)

type statusToml struct {
	Presente    bool `json:"presente"`
	Dominios    int  `json:"dominios"`
	Subdominios int  `json:"subdominios"`
	Conceptos   int  `json:"conceptos"`
}

type statusCache struct {
	Presente bool `json:"presente"`
	Fresco   bool `json:"fresco"`
}

type statusDiccDir struct {
	Presente   bool `json:"presente"`
	ArchivosMD int  `json:"archivos_md"`
}

type statusCodigo struct {
	ArchivosGo    int `json:"archivos_go"`
	ConDirectivas int `json:"con_directivas"`
	SinDirectivas int `json:"sin_directivas"`
}

type statusValidacion struct {
	Errores  int `json:"errores"`
	Warnings int `json:"warnings"`
}

type statusJSON struct {
	Estado     string            `json:"estado"`
	DiccToml   statusToml        `json:"dicc_toml"`
	Cache      statusCache       `json:"cache"`
	DiccDir    statusDiccDir     `json:"dicc_dir"`
	Codigo     statusCodigo      `json:"codigo"`
	Claves     int               `json:"claves"`
	Variables  int               `json:"variables"`
	Assets     int               `json:"assets"`
	Validacion *statusValidacion `json:"validacion"`
}

func taxonomyCounts(t *index.Taxonomy) (dominios, subdominios, conceptos int) {
	if t == nil {
		return 0, 0, 0
	}
	for _, d := range t.Dominios {
		dominios++
		subdominios += len(d.Subdominios)
		for _, s := range d.Subdominios {
			conceptos += len(s.Conceptos)
		}
	}
	return
}

func countMD(root string) (int, error) {
	dir := filepath.Join(root, "dicc")
	info, err := os.Stat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return 0, nil
		}
		return 0, err
	}
	if !info.IsDir() {
		return 0, nil
	}
	total := 0
	err = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
			total++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return total, nil
}

func runStatus(root, format string, stdout, stderr io.Writer) int {
	res, err := index.Check(root, index.Options{})
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}

	directivas := 0
	conDirectivas := 0
	for _, fm := range res.Project.Files {
		directivas += fm.Directives
		if fm.Directives > 0 {
			conDirectivas++
		}
	}
	totalGo := len(res.Project.Files)

	errores, warnings := 0, 0
	for _, d := range res.Diagnostics {
		if d.Severity == index.Error {
			errores++
		} else {
			warnings++
		}
	}

	tomlPresente := !res.Taxonomy.Missing
	dominios, subdominios, conceptos := taxonomyCounts(res.Taxonomy)

	diccInfo, statErr := os.Stat(filepath.Join(root, "dicc"))
	switch {
	case statErr == nil:
	case os.IsNotExist(statErr):
		diccInfo = nil
	default:
		fmt.Fprintf(stderr, "dicc: %v\n", statErr)
		return 2
	}
	diccPresente := diccInfo != nil
	archivosMD, err := countMD(root)
	if err != nil {
		fmt.Fprintf(stderr, "dicc: %v\n", err)
		return 2
	}

	upToDate := true
	if diccPresente {
		for ruta, contenido := range res.Generated {
			b, err := os.ReadFile(joinRoot(root, ruta))
			if err != nil {
				if os.IsNotExist(err) {
					upToDate = false
					break
				}
				fmt.Fprintf(stderr, "dicc: %v\n", err)
				return 2
			}
			if string(b) != contenido {
				upToDate = false
				break
			}
		}
	}

	assets := map[string]bool{}
	for _, a := range res.Project.Assets {
		assets[a.Path] = true
	}

	var estado, sugerencia string
	switch {
	case !tomlPresente && directivas == 0:
		estado, sugerencia = "SIN CONFIGURAR", "dicc init"
	case !tomlPresente:
		estado, sugerencia = "CÓDIGO SUELTO", "dicc keys --tree y completar dicc.toml"
	case errores > 0:
		estado, sugerencia = "CON ERRORES", "dicc check"
	case directivas == 0:
		estado, sugerencia = "TAXONOMÍA SOLA", "escribir //dicc:* en el código"
	case !diccPresente:
		estado, sugerencia = "LISTO PARA INDEXAR", "dicc index"
	case !upToDate:
		estado, sugerencia = "DESACTUALIZADO", "dicc index"
	default:
		estado = "OPERATIVO"
	}

	exitCode := 0
	switch estado {
	case "SIN CONFIGURAR", "CÓDIGO SUELTO", "CON ERRORES", "TAXONOMÍA SOLA":
		exitCode = 1
	}

	validacionJSON := (*statusValidacion)(nil)
	if tomlPresente {
		validacionJSON = &statusValidacion{Errores: errores, Warnings: warnings}
	}

	obj := statusJSON{
		Estado:   estado,
		DiccToml: statusToml{Presente: tomlPresente, Dominios: dominios, Subdominios: subdominios, Conceptos: conceptos},
		Cache:    statusCache{Presente: res.CachePresent, Fresco: res.CacheFresh},
		DiccDir:  statusDiccDir{Presente: diccPresente, ArchivosMD: archivosMD},
		Codigo: statusCodigo{
			ArchivosGo:    totalGo,
			ConDirectivas: conDirectivas,
			SinDirectivas: totalGo - conDirectivas,
		},
		Claves:     len(res.Project.Keys),
		Variables:  len(res.Project.Vars),
		Assets:     len(assets),
		Validacion: validacionJSON,
	}

	if format == "json" {
		b, err := json.MarshalIndent(obj, "", "  ")
		if err != nil {
			fmt.Fprintf(stderr, "dicc: %v\n", err)
			return 2
		}
		b = append(b, '\n')
		_, _ = stdout.Write(b)
		return exitCode
	}

	porcentaje := 0
	if totalGo > 0 {
		porcentaje = int(math.Floor(float64(conDirectivas)*100/float64(totalGo) + 0.5))
	}

	tomlTexto := "❌ ausente"
	if tomlPresente {
		tomlTexto = fmt.Sprintf("✅ presente (%d dominios, %d subdominios, %d conceptos)", dominios, subdominios, conceptos)
	}
	cacheTexto := "❌ ausente"
	if res.CachePresent {
		if res.CacheFresh {
			cacheTexto = "✅ presente, fresco"
		} else {
			cacheTexto = "✅ presente, desactualizado"
		}
	}
	diccTexto := "❌ ausente"
	if diccPresente {
		diccTexto = fmt.Sprintf("✅ presente (%d archivos .md)", archivosMD)
	}
	validacionTexto := "n/a"
	if validacionJSON != nil {
		validacionTexto = fmt.Sprintf("%d errores, %d warnings", validacionJSON.Errores, validacionJSON.Warnings)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "%-14s%s\n", "dicc.toml", tomlTexto)
	fmt.Fprintf(&b, "%-14s%s\n", ".dicc-cache/", cacheTexto)
	fmt.Fprintf(&b, "%-14s%s\n\n", "dicc/", diccTexto)
	b.WriteString("Código:\n")
	fmt.Fprintf(&b, "  %-22s%d\n", "archivos .go", totalGo)
	fmt.Fprintf(&b, "  %-22s%d  (%d%%)\n", "con directivas", conDirectivas, porcentaje)
	fmt.Fprintf(&b, "  %-22s%d\n", "sin directivas", totalGo-conDirectivas)
	b.WriteString("\n")
	fmt.Fprintf(&b, "%-24s%d\n", "Claves:", obj.Claves)
	fmt.Fprintf(&b, "%-24s%d\n", "Variables:", obj.Variables)
	fmt.Fprintf(&b, "%-24s%d\n", "Assets:", obj.Assets)
	b.WriteString("\n")
	fmt.Fprintf(&b, "%-24s%s\n", "Validación:", validacionTexto)
	b.WriteString("\n")
	fmt.Fprintf(&b, "Estado: %s\n", estado)
	if sugerencia != "" {
		fmt.Fprintf(&b, "Sugerencia: %s\n", sugerencia)
	}

	_, _ = io.WriteString(stdout, b.String())
	return exitCode
}
