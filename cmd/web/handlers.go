package main

import (
	"fmt"
	"net/http"
	"strconv"
)


func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")
	w.Write([]byte("Snippetbox"))
}

func snippetCreateFormHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Snippet:Create:GET"))
}

func snippetCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Snippet:Create:POST"))
}

func snippetViewHandler(w http.ResponseWriter, r *http.Request) {
	snippetId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || snippetId < 1 {
		http.NotFound(w, r)
		return
	}

	// w.Write(fmt.Appendf([]byte{}, "Snippet:View [%v]", snippetId))
	fmt.Fprintf(w, "Snippet:View [%v]", snippetId)
}
