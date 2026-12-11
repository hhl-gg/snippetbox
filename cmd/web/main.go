package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
)

const (
	DEFAULT_PORT = 4000
)

type application struct {
	logger *slog.Logger
}

func main() {
	srvPort := flag.Int("port", DEFAULT_PORT, "Server port")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level: slog.LevelDebug,
	}))

	app := &application{
		logger: logger,
	}

	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", app.homeHandler)
	mux.HandleFunc("GET /snippets/{id}/view", app.snippetViewHandler)
	mux.HandleFunc("GET /snippets/create", app.snippetCreateFormHandler)
	mux.HandleFunc("POST /snippets/create", app.snippetCreateHandler)

	logger.Info(fmt.Sprintf("running on: %d", *srvPort))

	err := http.ListenAndServe(fmt.Sprintf(":%d", *srvPort), mux)
	logger.Error(err.Error())
	os.Exit(1)
}
