//go:build !js

package main

import (
	"log"
	"net/http"
)

// main [Private]: the same app without a browser build, on http://localhost:8090/layout-demo/
func main() {
	a, err := newDemo("/layout-demo", "/start", "data")
	if err != nil {
		log.Fatal(err)
	}
	log.Print("open http://localhost:8090/layout-demo/")
	log.Fatal(http.ListenAndServe("127.0.0.1:8090", a))
}
