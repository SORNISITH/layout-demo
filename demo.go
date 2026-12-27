package main

import (
	"errors"
	"io/fs"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"

	"github.com/gin-gonic/gin"
)

// demo [Private]: the app, started again after its settings change.
type demo struct {
	mu               sync.RWMutex
	app              *app
	base, start, dir string
}

// newDemo [Private]: starts the app.
func newDemo(base, start, dir string) (*demo, error) {
	a, err := newApp(base, start, dir)
	return &demo{app: a, base: base, start: start, dir: dir}, err
}

// ServeHTTP [Public]: answers with the app.
func (d *demo) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if path := r.URL.Path; r.Method == http.MethodPost && (path == d.base+"/settings-dev" || path == d.base+"/reset") {
		d.change(w, r)
		return
	}
	d.mu.RLock()
	a := d.app
	d.mu.RUnlock()
	a.ServeHTTP(w, r)
}

// change [Private]: saves and starts the app again; settings that do not work are taken back.
func (d *demo) change(w http.ResponseWriter, r *http.Request) {
	d.mu.Lock()
	defer d.mu.Unlock()
	path := filepath.Join(d.dir, settingsFile)
	old, readErr := os.ReadFile(path)
	out := httptest.NewRecorder()
	d.app.ServeHTTP(out, r)
	if out.Code < 300 {
		next, err := newApp(d.base, d.start, d.dir)
		if err != nil {
			if errors.Is(readErr, fs.ErrNotExist) {
				err = errors.Join(err, os.Remove(path))
			} else if readErr == nil {
				err = errors.Join(err, os.WriteFile(path, old, 0o644))
			}
			out = httptest.NewRecorder()
			c, _ := gin.CreateTestContext(out)
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		} else {
			d.app = next
		}
	}
	maps.Copy(w.Header(), out.Header())
	w.WriteHeader(out.Code)
	_, _ = w.Write(out.Body.Bytes())
}
