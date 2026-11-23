package httpx

import (
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// SPA serves a Vite/React build directory: real files when present, otherwise index.html.
// API and other registered routes must be mounted before this catch-all.
func SPA(webDir string) http.Handler {
	root := filepath.Clean(webDir)
	index := filepath.Join(root, "index.html")
	fileServer := http.FileServer(http.Dir(root))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		urlPath := path.Clean("/" + r.URL.Path)
		if urlPath == "/" {
			http.ServeFile(w, r, index)
			return
		}

		rel := strings.TrimPrefix(urlPath, "/")
		full := filepath.Join(root, filepath.FromSlash(rel))
		if !isUnderRoot(root, full) {
			http.NotFound(w, r)
			return
		}

		info, err := os.Stat(full)
		if err == nil && !info.IsDir() {
			fileServer.ServeHTTP(w, r)
			return
		}

		http.ServeFile(w, r, index)
	})
}

func isUnderRoot(root, candidate string) bool {
	rel, err := filepath.Rel(root, candidate)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}
