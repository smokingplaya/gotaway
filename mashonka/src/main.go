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
		req.Response.StatusCode = 200
		req.Header.Set("Content-Type", "application/json")

		fmt.Fprintf(wtr, "{\"msg\": \"Hello world\"}")
	})

	server := http.Server {
		Addr: "127.0.0.1:6631",
	}

	err := server.ListenAndServe()

	if err != nil {
		slog.Error(UniversalErr, "err", err)
		return
	}
}