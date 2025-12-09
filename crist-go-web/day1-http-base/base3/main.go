package main

import (
	"fmt"
	"net/http"

	"gee"
)

func main() {
	r := gee.New()
	r.GET("/", func(w http.ResponseWriter, req *http.Request) {
		_, _ = fmt.Fprintf(w, "URL.Path = %q\n", req.URL.Path)
	})
	r.GET("/hello", func(w http.ResponseWriter, req *http.Request) {
		for k, v := range req.URL.Query() {
			_, _ = fmt.Fprintf(w, "URL.Query: %s = %s\n", k, v)
		}
	})
	_ = r.Run(":9090")
}
