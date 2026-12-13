package apptest

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nileshnk/reddit-migrate/internal/api"
	"github.com/nileshnk/reddit-migrate/internal/testutil"
	"github.com/go-chi/chi/v5"
)

// NewAPITestServer returns an httptest server with only API routes registered.
func NewAPITestServer(t *testing.T) *httptest.Server {
	t.Helper()

	r := chi.NewRouter()
	r.Route("/api", api.Router)
	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
}

// NewFullTestServer returns an httptest server serving static files and API routes.
func NewFullTestServer(t *testing.T) *httptest.Server {
	t.Helper()
	testutil.InitTestLoggers()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	root := wd
	for i := 0; i < 5; i++ {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		root = filepath.Dir(root)
	}
	staticPath := filepath.Join(root, "web", "static")
	if _, err := os.Stat(staticPath); err != nil {
		t.Fatalf("static path not found: %v", err)
	}

	r := chi.NewRouter()
	fileServer(r, "/", http.Dir(staticPath))
	r.Route("/api", api.Router)

	srv := httptest.NewServer(r)
	t.Cleanup(srv.Close)
	return srv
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

// SetupMockedReddit configures fake Reddit and returns the fake server and API test server.
func SetupMockedReddit(t *testing.T) (*testutil.FakeReddit, *httptest.Server) {
	t.Helper()
	testutil.InitTestLoggers()
	apiSrv := NewAPITestServer(t)
	fr := testutil.NewFakeReddit(t)
	fr.ConfigureHTTPClient()
	t.Cleanup(testutil.ResetHTTPClient)
	return fr, apiSrv
}
