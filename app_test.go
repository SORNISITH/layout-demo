package main

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestDemo(t *testing.T) {
	gin.SetMode(gin.TestMode)
	dir := t.TempDir()
	open := func() *app {
		t.Helper()
		a, err := newApp("/demo", "/start", dir)
		if err != nil {
			t.Fatal(err)
		}
		return a
	}
	a := open()
	call := func(method, path, body string, status int) string {
		t.Helper()
		w := httptest.NewRecorder()
		a.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s %s: %d, want %d: %.300s", method, path, w.Code, status, w.Body)
		}
		return w.Body.String()
	}
	call("GET", "/demo/", "", 303)
	for path, want := range map[string]string{
		"/demo/start": "pricing.json", "/demo/start.js": "fetch(", "/demo/start.css": ":root", "/demo/shop/": "Desk lamp", "/demo/shop/p/clock": "It makes no noise", "/demo/img/clock.svg": "<svg",
		"/demo/view/pricing": "Simple prices", "/demo/layout-dev": "Layout editor", "/demo/layout-dev/cards": "<html", "/demo/studio": "Pricing",
		"/demo/settings-dev": "storefront-ui", "/demo/monitor": "Example data",
		"/demo/dev-tools.js": `[{"name":"Layout dev","url":"/demo/layout-dev"},{"name":"Settings dev","url":"/demo/settings-dev"},{"name":"UI studio","url":"/demo/studio"},{"name":"Monitor","url":"/demo/monitor"}]`,
	} {
		if !strings.Contains(call("GET", path, "", 200), want) {
			t.Error(path, "has no", want)
		}
	}
	call("GET", "/demo/view/nothing", "", 404)
	call("GET", "/demo/data/..%2fgo.mod", "", 404)

	// a saved layout changes the shop, also after the app starts again
	hidden := "[part~=\"footer\"]"
	if strings.Contains(call("GET", "/demo/shop/", "", 200), hidden) {
		t.Fatal("the test looks for the wrong text")
	}
	version := call("GET", "/demo/layout-dev/version", "", 200)
	call("POST", "/demo/layout-dev", `{"pages":{},"parts":{"*":[{"part":"navigation"},{"part":"content"},{"part":"footer","hide":true}]}}`, 200)
	before := call("GET", "/demo/shop/", "", 200)
	if !strings.Contains(before, "display:none!important") {
		t.Error("the layout is not used")
	}
	next := call("GET", "/demo/layout-dev/version", "", 200)
	if version == next || !strings.HasPrefix(next, "0 ") {
		t.Error("version", version, next)
	}
	a = open()
	if call("GET", "/demo/shop/", "", 200) != before || call("GET", "/demo/layout-dev/version", "", 200) != next {
		t.Error("a new start changes the page")
	}

	// files: download, delete, open again
	file := call("GET", "/demo/data/layout.config", "", 200)
	call("DELETE", "/demo/data/layout.config", "", 204)
	call("DELETE", "/demo/data/layout.config", "", 404)
	call("POST", "/demo/data/layout.config", file, 204)
	if call("GET", "/demo/data/layout.config", "", 200) != file {
		t.Error("another file came back")
	}
	call("POST", "/demo/data/layout.config", "{", 400)
	call("POST", "/demo/data/page.txt", "{}", 400)
	design := strings.Replace(call("GET", "/demo/data/pricing.json", "", 200), "Simple prices", "Our prices", 1)
	call("POST", "/demo/data/pricing.json", design, 204)
	call("POST", "/demo/data/second.json", design, 204)
	if !strings.Contains(call("GET", "/demo/view/second", "", 200), "Our prices") || !strings.HasPrefix(call("POST", "/demo/studio/export/second", design, 200), "PK") {
		t.Error("the design is not used")
	}
	call("POST", "/demo/reset", "", 204)
	if text := call("GET", "/demo/start", "", 200); strings.Contains(text, "second") || strings.Contains(text, "layout.config") || !strings.Contains(call("GET", "/demo/view/pricing", "", 200), "Simple prices") {
		t.Error("not the first state")
	}
}

func TestSettings(t *testing.T) {
	gin.SetMode(gin.TestMode)
	d, err := newDemo("/demo", "/start", t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path, body string, status int) string {
		t.Helper()
		w := httptest.NewRecorder()
		d.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
		if w.Code != status {
			t.Fatalf("%s %s: %d, want %d: %.300s", method, path, w.Code, status, w.Body)
		}
		return w.Body.String()
	}
	save := func(values string, status int) {
		t.Helper()
		_, version, _ := strings.Cut(call("GET", "/demo/settings-dev", "", 200), `"version":"`)
		version, _, _ = strings.Cut(version, `"`)
		call("POST", "/demo/settings-dev", `{"version":"`+version+`","values":{"storefront-ui":`+values+`}}`, status)
	}
	save(`{"Theme":"wrong"}`, 400)
	save(`{"Title":"Sok Shop"}`, 200)
	save(`{"Title":"Other","Lang":"wrong"}`, 400)
	if !strings.Contains(call("GET", "/demo/shop/", "", 200), "Sok Shop") {
		t.Error("the title is not used, or a wrong setting changed it")
	}
	if _, err := newDemo("/demo", "/start", d.dir); err != nil {
		t.Error("a wrong setting is still saved:", err)
	}
	call("POST", "/demo/reset", "", 204)
	if !strings.Contains(call("GET", "/demo/shop/", "", 200), "Demo Shop") {
		t.Error("reset keeps the settings")
	}
}
