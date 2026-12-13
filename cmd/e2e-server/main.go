//go:build e2e

package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/nileshnk/reddit-migrate/internal/api"
	"github.com/nileshnk/reddit-migrate/internal/config"
	"github.com/nileshnk/reddit-migrate/internal/testutil"
	"github.com/go-chi/chi/v5"
)

func main() {
	config.InfoLogger = log.New(os.Stdout, "INFO: ", log.LstdFlags)
	config.ErrorLogger = log.New(os.Stderr, "ERROR: ", log.LstdFlags)
	config.DebugLogger = log.New(os.Stdout, "DEBUG: ", log.LstdFlags)
	config.LoadConfig()

	fake, err := testutil.StartStandaloneFakeReddit()
	if err != nil {
		log.Fatalf("fake reddit: %v", err)
	}
	defer fake.Close()

	os.Setenv("REDDIT_OAUTH_URL", fake.URL())
	os.Setenv("REDDIT_BASE_URL", fake.URL())
	testutil.ConfigureHTTPClientForBaseURL(fake.URL())

	addr := os.Getenv("GO_ADDR")
	if addr == "" {
		addr = "127.0.0.1:5005"
	}

	r := chi.NewRouter()
	staticPath := findStaticPath()
	fileServer(r, "/", http.Dir(staticPath))
	r.Route("/api", api.Router)

	log.Printf("E2E server on http://%s (fake Reddit: %s)", addr, fake.URL())
	go func() {
		if err := http.ListenAndServe(addr, r); err != nil {
			log.Fatalf("server: %v", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}

func findStaticPath() string {
	wd, _ := os.Getwd()
	for i := 0; i < 6; i++ {
		p := filepath.Join(wd, "web", "static")
		if _, err := os.Stat(p); err == nil {
			return p
		}
		wd = filepath.Dir(wd)
	}
	log.Fatal("web/static not found")
	return ""
}

func fileServer(r chi.Router, path string, root http.FileSystem) {
	if path != "/" && path[len(path)-1] != '/' {
		r.Get(path, http.RedirectHandler(path+"/", http.StatusMovedPermanently).ServeHTTP)
		path += "/"
	}
	path += "*"
	r.Get(path, func(w http.ResponseWriter, req *http.Request) {
		rctx := chi.RouteContext(req.Context())
		pathPrefix := strings.TrimSuffix(rctx.RoutePattern(), "/*")
		fs := http.StripPrefix(pathPrefix, http.FileServer(root))
		fs.ServeHTTP(w, req)
	})
}
