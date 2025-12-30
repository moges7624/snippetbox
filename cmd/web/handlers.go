package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

func(app *application) home(w http.ResponseWriter, r *http.Request) {
	files := []string{
		"./ui/html/base.tmpl",
		"./ui/html/partials/nav.tmpl",
		"./ui/html/pages/home.tmpl",
	}
	ts, err := template.ParseFiles(files...)
	if err != nil {
		app.serverError(w, r, err)
		return
	}

	err = ts.ExecuteTemplate(w, "base", nil)
	if err != nil {
		app.serverError(w, r, err)
	}
}

func(app *application) snippetView(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}

	fmt.Fprintf(w, "displaying a snippet with id %d", id)
}

func(app *application) snippetCreate(w http.ResponseWriter, _ *http.Request) {
	w.Write([]byte("displaying a form to create a snippet"))
}

func(app *application) snippetCreatePost(w http.ResponseWriter, _ *http.Request) {
	w.Header().Add("Server", "go")
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("creating snippets"))
}

