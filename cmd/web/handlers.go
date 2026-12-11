package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)


func (app *application) homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")

	templates := []string{
		"./ui/html/base.tmpl.html",
		"./ui/html/partials/nav.tmpl.html",
		"./ui/html/pages/home.tmpl.html",
	}

	ts, err := template.ParseFiles(templates...)
	if err != nil {
		app.processServerError(w, r, err)
		return
	}

	err = ts.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.processServerError(w, r, err)
	}
}

func (app *application) snippetCreateFormHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Snippet:Create:GET"))
}

func (app *application) snippetCreateHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Snippet:Create:POST"))
}

func (app *application) snippetViewHandler(w http.ResponseWriter, r *http.Request) {
	snippetId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || snippetId < 1 {
		http.NotFound(w, r)
		return
	}

	// w.Write(fmt.Appendf([]byte{}, "Snippet:View [%v]", snippetId))
	fmt.Fprintf(w, "Snippet:View [%v]", snippetId)
}
