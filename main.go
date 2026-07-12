package main

import (
	"fmt"
	"net/http"
)

func main() {
	// this is a blogging website for personal blogs
	// we need to setup a http server first
	http.HandleFunc("hello", hello)
	http.HandleFunc("headers", headers)

}

func hello(w http.ResponseWriter, req *http.Request) {
	fmt.Fprintf(w, "hello\n")
}

func headers(w http.ResponseWriter, req *http.Request) {
	for name, headers := range req.Header {
		for _, h := range headers {
			fmt.Fprintf(w, "%v: %v\n", name, h)
		}
	}
}
