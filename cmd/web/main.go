package main

import (
	"fmt"
	"log"
	"net/http"
)

const (
	PORT = 4000
)

func main() {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./ui/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", homeHandler)
	mux.HandleFunc("GET /snippets/{id}/view", snippetViewHandler)
	mux.HandleFunc("GET /snippets/create", snippetCreateFormHandler)
	mux.HandleFunc("POST /snippets/create", snippetCreateHandler)

	log.Printf("running on: %d\n", PORT)

	err := http.ListenAndServe(fmt.Sprintf(":%d", PORT), mux)
	log.Fatal(err)
}
