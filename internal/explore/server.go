package explore

import (
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// DefaultPort es el puerto por defecto del explorador.
const DefaultPort = 8765

//go:embed static
var staticFiles embed.FS

// NewHandler arma el handler de solo lectura. No conoce el puerto: valida el
// nombre de host, no el puerto, y solo acepta loopback.
func NewHandler(root string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", serveIndex)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServerFS(mustSub(staticFiles, "static"))))
	mux.HandleFunc("GET /api/snapshot", serveSnapshot(root))

	return withSecurity(withLocalHost(mux))
}

// Serve escucha en 127.0.0.1 y sirve hasta que el proceso termina.
func Serve(root string, port int, stdout io.Writer) error {
	ln, err := net.Listen("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)))
	if err != nil {
		return fmt.Errorf("no se pudo abrir el puerto %d: %w", port, err)
	}
	srv := &http.Server{
		Handler:           NewHandler(root),
		ReadHeaderTimeout: 5 * time.Second,
	}
	fmt.Fprintf(stdout, "Explorador: http://%s\n", ln.Addr().String())
	fmt.Fprintln(stdout, "Ctrl-C para salir.")
	if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}

func serveIndex(w http.ResponseWriter, _ *http.Request) {
	data, err := staticFiles.ReadFile("static/index.html")
	if err != nil {
		http.Error(w, "no se pudo cargar la interfaz", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(data)
}

func serveSnapshot(root string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		snap, err := Build(root)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "no se pudo leer el proyecto: "+err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(snap)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}

const contentSecurityPolicy = "default-src 'self'; img-src 'self' data:; style-src 'self'; " +
	"script-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'"

func withSecurity(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", contentSecurityPolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func withLocalHost(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		host = strings.Trim(host, "[]")
		switch host {
		case "127.0.0.1", "::1", "localhost":
			next.ServeHTTP(w, r)
		default:
			http.Error(w, "host no permitido", http.StatusForbidden)
		}
	})
}

func mustSub(fsys fs.FS, dir string) fs.FS {
	sub, err := fs.Sub(fsys, dir)
	if err != nil {
		panic(err)
	}
	return sub
}
