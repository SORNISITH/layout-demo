package main

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"syscall/js"

	"github.com/gin-gonic/gin"
)

// main [Private]: gives the app to site/sw.js, which sends it every request of the page.
func main() {
	gin.DefaultWriter = bytes.NewBuffer(nil)
	page := js.Global().Get("page")
	a, err := newDemo(page.Get("base").String(), page.Get("start").String(), "/data")
	if err != nil {
		log.Fatal(err)
	}
	page.Call("ready", js.FuncOf(func(_ js.Value, args []js.Value) any {
		method, address, kind, done := args[0].String(), args[1].String(), args[2].String(), args[4]
		body := make([]byte, args[3].Length())
		js.CopyBytesToGo(body, args[3])
		// reading a file waits for JavaScript, so not in this call
		go func() {
			r := httptest.NewRequest(method, address, bytes.NewReader(body))
			if kind != "" {
				r.Header.Set("Content-Type", kind)
			}
			w := httptest.NewRecorder()
			a.ServeHTTP(w, r)
			out := js.Global().Get("Uint8Array").New(w.Body.Len())
			js.CopyBytesToJS(out, w.Body.Bytes())
			done.Invoke(w.Code, headers(w.Header()), out)
		}()
		return nil
	}))
	select {}
}

// headers [Private]: [["Content-Type", "text/html"]] for JavaScript.
func headers(all http.Header) []any {
	list := []any{}
	for name, values := range all {
		for _, value := range values {
			list = append(list, []any{name, value})
		}
	}
	return list
}
