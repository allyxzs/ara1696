package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func handle(method, path string, body []byte) (int, string, []byte) {
	switch {
	case method == "GET" && path == "/":
		return 200, "text/html; charset=utf-8", []byte(PAGE)
	case method == "GET" && path == "/api/health":
		return 200, "application/json", []byte(`{"ok":true,"agente":"ara1696","porta":16960}`)
	case method == "GET" && path == "/api/demo":
		out, _ := json.Marshal(Demo())
		return 200, "application/json", out
	case method == "POST" && path == "/api/review":
		s, err := Analyze(body)
		if err != nil {
			out, _ := json.Marshal(map[string]string{"error": err.Error()})
			return 400, "application/json", out
		}
		out, _ := json.Marshal(s)
		return 200, "application/json", out
	default:
		return 404, "application/json", []byte(`{"error":"not found"}`)
	}
}

func serve() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		code, ct, out := handle(r.Method, r.URL.Path, body)
		w.Header().Set("Content-Type", ct)
		w.WriteHeader(code)
		_, _ = w.Write(out)
	})
	fmt.Println("ARA 1696 at http://127.0.0.1:16960")
	return http.ListenAndServe("127.0.0.1:16960", mux)
}
