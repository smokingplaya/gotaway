package main

import (
	"fmt"
	"log/slog"
	"net/http"
)

const UniversalErr = "shit happened.."

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /", func(wtr http.ResponseWriter, req *http.Request) {
		wtr.Header().Set("Content-Type", "application/json")
		wtr.WriteHeader(http.StatusOK)

		fmt.Fprintf(wtr, `{"msg": "Hello world"}`)
	})

	// HTCPCP fan #1
	mux.HandleFunc("GET /mashonka", func(wtr http.ResponseWriter, req *http.Request) {
		wtr.WriteHeader(http.StatusTeapot)
	})

	server := http.Server {
		Addr: "127.0.0.1:6631",
		Handler: mux,
	}

	err := server.ListenAndServe()

	if err != nil {
		slog.Error(UniversalErr, "err", err)
		return
	}
}