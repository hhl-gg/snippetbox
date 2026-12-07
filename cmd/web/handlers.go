package main

import (
	"fmt"
	"html/template"
	"log"
	"net/http"
	"strconv"
)


func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")

	templates := []string{
		"./ui/html/base.tmpl.html",
		"./ui/html/partials/nav.tmpl.html",
		"./ui/html/pages/home.tmpl.html",
	}

	ts, err := template.ParseFiles(templates...)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	err = ts.ExecuteTemplate(w, "base", nil)
	if err != nil {
		log.Print(err.Error())
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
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
