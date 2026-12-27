// Package main:
//
//	./build.sh public /start   # the demo as a static website
//	go run .                   # the same app with a server
//
// Pages: /start /shop/ /view/:name /layout-dev /studio /settings-dev /monitor
package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"

	devui "github.com/SORNISITH/dev-ui"
	layoutmoduleapp "github.com/SORNISITH/layout-module-app"
	layoutui "github.com/SORNISITH/layout-ui"
	settingsapi "github.com/SORNISITH/settings-api"
	storefrontui "github.com/SORNISITH/storefront-ui"
	uistudio "github.com/SORNISITH/ui-studio"
	"github.com/gin-gonic/gin"
)

//go:embed web
var web embed.FS

var pages = template.Must(template.ParseFS(web, "web/*.html"))

const layoutFile, settingsFile = "layout.config", "app.config"

// app [Private]: the demo with its files.
type app struct {
	*gin.Engine
	base, dir string
	layout    *layoutui.Module
	studio    *uistudio.Module
}

// newApp [Private]: connects the modules; base is "/layout-demo", start the first page, dir the place of the files.
func newApp(base, start, dir string) (*app, error) {
	a := &app{Engine: gin.New(), base: base, dir: dir}
	a.Use(gin.Recovery(), func(c *gin.Context) {
		if path := c.Request.URL.Path; path == base+"/" || path == base+"/index.html" {
			c.Redirect(http.StatusSeeOther, base+start)
			c.Abort()
		}
	}, a.sameVersion)
	if err := os.MkdirAll(a.file("designs"), 0o755); err != nil {
		return nil, err
	}
	// Everybody may use the tools: the files are in the browser of the visitor.
	allow := func(*gin.Context) bool { return true }
	if err := devui.New(devui.Config{Router: a.Engine, Dev: true, Prefix: base + "/dev-tools.js", Allow: allow, Tools: []devui.Tool{{Name: "Monitor", URL: base + "/monitor"}}}).Init(); err != nil {
		return nil, err
	}

	a.layout = layoutui.New(layoutui.Config{Router: a.Engine, File: a.file(layoutFile), Theme: "light"})
	if err := a.layout.Init(); err != nil {
		return nil, err
	}
	err := layoutmoduleapp.New(layoutmoduleapp.Config{Router: a.Engine, Layout: a.layout, Dev: true, Prefix: base + "/layout-dev", Allow: allow, UI: []string{base + "/view/pricing"}}).Init()
	if err != nil {
		return nil, err
	}
	a.studio = uistudio.New(uistudio.Config{Router: a.Engine, Dev: true, Prefix: base + "/studio", Dir: a.file("designs"), Owner: "github.com/you", Allow: allow})
	if err := a.studio.Init(); err != nil {
		return nil, err
	}
	settings := settingsapi.New(settingsapi.Config{Router: a.Engine, Dev: true, File: a.file(settingsFile), Prefix: base + "/settings-dev", Allow: allow})
	config := shop(a.Group(base+"/shop"), base)
	if err := settings.Read("storefront-ui", &config, "Title", "Description", "Lang", "Currency", "Theme", "Scale", "CSS"); err != nil {
		return nil, err
	}
	if err := errors.Join(settings.Init(), storefrontui.New(config).Init()); err != nil {
		return nil, err
	}
	a.GET(base+"/monitor", asset("web/monitor.html", "text/html; charset=utf-8"))
	a.GET(base+"/start", a.handleStart)
	a.GET(base+"/start.css", asset("web/start.css", "text/css; charset=utf-8"))
	a.GET(base+"/start.js", asset("web/start.js", "text/javascript; charset=utf-8"))
	a.GET(base+"/img/:file", handleImage)
	a.GET(base+"/view/:name", a.handleDesign)
	a.GET(base+"/data/:file", a.handleDownload)
	a.POST(base+"/data/:file", a.handleOpen)
	a.DELETE(base+"/data/:file", a.handleDelete)
	a.POST(base+"/reset", a.handleReset)
	if len(a.files()) == 0 {
		err = a.example()
	}
	return a, err
}

// file [Private]: "layout.config" -> "/data/layout.config"
func (a *app) file(name string) string { return filepath.Join(a.dir, name) }

// sameVersion [Private]: the browser stops and starts the app when it wants; open pages must not reload for that.
func (a *app) sameVersion(c *gin.Context) {
	started, _, _ := strings.Cut(a.layout.Version(), " ")
	w := &fixedWriter{ResponseWriter: c.Writer, started: []byte(started)}
	c.Writer = w
	c.Next()
}

// fixedWriter [Private]: writes 0 for the start time of the app.
type fixedWriter struct {
	gin.ResponseWriter
	started []byte
}

// Write [Public]: sends one part of the page.
func (w *fixedWriter) Write(data []byte) (int, error) {
	text := bytes.ReplaceAll(data, w.started, []byte("0"))
	// demo.go starts the app again after each change
	_, err := w.ResponseWriter.Write(bytes.Replace(text, []byte("The app still runs with the old settings. Stop it and start it again."), []byte("The demo uses the new settings now. Open the shop to see them."), 1))
	return len(data), err
}

// WriteString [Public]: sends one part of the page.
func (w *fixedWriter) WriteString(data string) (int, error) { return w.Write([]byte(data)) }

// example [Private]: saves the first design.
func (a *app) example() error {
	content, err := web.ReadFile("web/pricing.json")
	if err != nil {
		return err
	}
	return a.save("pricing.json", content)
}

// save [Private]: checks and writes layout.config or a design.
func (a *app) save(name string, content []byte) error {
	if name == layoutFile {
		var layout layoutui.Layout
		if err := json.Unmarshal(content, &layout); err != nil {
			return err
		}
		now, err := a.layout.Layout()
		if err != nil {
			return err
		}
		layout.Version = now.Version
		_, err = a.layout.Save(layout)
		return err
	}
	name, ok := strings.CutSuffix(name, ".json")
	if !ok {
		return errors.New("open a file layout.config or my-page.json")
	}
	var design uistudio.Design
	if err := json.Unmarshal(content, &design); err != nil {
		return err
	}
	design.Version = ""
	if old, err := a.studio.Design(name); err == nil {
		design.Version = old.Version
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	_, err := a.studio.Save(name, &design)
	return err
}

// saved [Private]: one file of the visitor.
type saved struct{ Name, Page string }

// files [Private]: layout.config and all designs.
func (a *app) files() []saved {
	list := []saved{}
	if _, err := os.Stat(a.file(layoutFile)); err == nil {
		list = append(list, saved{layoutFile, a.base + "/shop/"})
	}
	designs, _ := filepath.Glob(a.file("designs/*.json"))
	for _, path := range designs {
		name := filepath.Base(path)
		list = append(list, saved{name, a.base + "/view/" + strings.TrimSuffix(name, ".json")})
	}
	return list
}

// find [Private]: the path of a saved file, "" for every other name.
func (a *app) find(name string) string {
	if !slices.ContainsFunc(a.files(), func(f saved) bool { return f.Name == name }) {
		return ""
	}
	if name == layoutFile {
		return a.file(name)
	}
	return a.file("designs/" + name)
}

// show [Private]: sends a page of the folder web.
func show(c *gin.Context, name string, data any) {
	var out bytes.Buffer
	if err := pages.ExecuteTemplate(&out, name, data); err != nil {
		c.String(http.StatusInternalServerError, "%v", err)
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", out.Bytes())
}

// asset [Private]: sends a file of the folder web.
func asset(name, kind string) gin.HandlerFunc {
	content, err := web.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return func(c *gin.Context) { c.Data(http.StatusOK, kind, content) }
}

// handleStart [Route]: GET /start
func (a *app) handleStart(c *gin.Context) {
	show(c, "start.html", gin.H{"Base": a.base, "Files": a.files()})
}

// handleDesign [Route]: GET /view/:name
func (a *app) handleDesign(c *gin.Context) {
	design, err := a.studio.Design(c.Param("name"))
	if err != nil {
		c.String(http.StatusNotFound, "There is no design with this name.")
		return
	}
	body, css, err := design.Preview()
	if err != nil {
		c.String(http.StatusInternalServerError, "%v", err)
		return
	}
	show(c, "design.html", gin.H{"Title": design.Title, "CSS": template.CSS(css), "Body": template.HTML(body)})
}

// handleDownload [Route]: GET /data/:file
func (a *app) handleDownload(c *gin.Context) {
	path := a.find(c.Param("file"))
	content, err := os.ReadFile(path)
	if path == "" || err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "This file is not saved."})
		return
	}
	c.Header("Content-Disposition", `attachment; filename="`+filepath.Base(path)+`"`)
	c.Data(http.StatusOK, "application/json", content)
}

// handleOpen [Route]: POST /data/:file
func (a *app) handleOpen(c *gin.Context) {
	content, err := io.ReadAll(http.MaxBytesReader(c.Writer, c.Request.Body, 4<<20))
	if err == nil {
		err = a.save(c.Param("file"), content)
	}
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}

// handleDelete [Route]: DELETE /data/:file
func (a *app) handleDelete(c *gin.Context) {
	path := a.find(c.Param("file"))
	if path == "" || os.Remove(path) != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "This file is not saved."})
		return
	}
	c.Status(http.StatusNoContent)
}

// handleReset [Route]: POST /reset
func (a *app) handleReset(c *gin.Context) {
	var err error
	for _, f := range a.files() {
		err = errors.Join(err, os.Remove(a.find(f.Name)))
	}
	if gone := os.Remove(a.file(settingsFile)); !errors.Is(gone, fs.ErrNotExist) {
		err = errors.Join(err, gone)
	}
	if err = errors.Join(err, a.example()); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.Status(http.StatusNoContent)
}
