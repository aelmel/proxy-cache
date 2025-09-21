package main

import (
	"log/slog"
	"net/http"
	"os"

	"proxy-cache/server"
)

func main() {
	srv := server.NewServer()

	http.HandleFunc("/", srv.Router)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8181"
	}

	slog.Info("Starting server", "port", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		slog.Error("Server failed to start", "error", err)
		os.Exit(1)
	}
}
