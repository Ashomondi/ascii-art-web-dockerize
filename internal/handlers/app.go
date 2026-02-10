// Package handlers
package handlers

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
	"strconv"

	"ascii-art-web-dockerize/internal/models"
	"ascii-art-web-dockerize/pkg"
)

// Application holds the dependencies for our handlers (like templates).
type Application struct {
	Templates *template.Template
}

// NewApplication parses templates once during initialization.
func NewApplication() (*Application, error) {
	// Parse all *.html files in the templates directory
	// This makes it scalable: add more files, they get loaded automatically.
	tmplPath := filepath.Join("templates", "*.html")

	tmpl, err := template.ParseGlob(tmplPath)
	if err != nil {
		return nil, err
	}

	return &Application{
		Templates: tmpl,
	}, nil
}

// Home handles the root request.
func (app *Application) Home(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		errorHandler(http.StatusNotFound, app, w)
		return
	}

	data := models.PageData{
		Title:   "ASCII Art Web",
		Message: "Go ahead and pick your Style!",
	}

	// We use "index.html" because that is the filename in /templates
	err := app.Templates.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

// ASCII handles the ascii-art banner request
func (app *Application) ASCII(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/ascii-art" {
		// http.NotFound(w, r)
		errorHandler(http.StatusNotFound, app, w)
		return
	}

	if r.Method != http.MethodPost {
		// redirect back to homepage
		// errorHandler(http.StatusBadRequest, app, w)
		// http.Redirect(w, r, "/", http.StatusBadRequest)
		errorHandler(http.StatusBadRequest, app, w)
		return
	}

	selectedBanner := r.PostFormValue("banner")
	selectedBanner = "static/banner/" + selectedBanner + ".txt"
	bannerLines, err := pkg.ReadBannerFile(selectedBanner)
	if err != nil {
		errorHandler(http.StatusInternalServerError, app, w)
		return
	}
	log.Printf("User Input: %v", r.PostFormValue("input"))
	userInput := r.PostFormValue("input")

	if userInput == "" {
		log.Printf("Empty User Input: Lenght %d", len(userInput))
	}

	parsedUserInput := pkg.ParseNewline(userInput)
	log.Printf("len Parsed User input: %d", len(parsedUserInput))
	log.Printf("Parsed User Input: %v", parsedUserInput)
	bannerArt := pkg.BuildBanner(bannerLines, parsedUserInput)

	data := models.PageData{
		Title:   "ASCII Art Web",
		Message: "Great Choice!",
		Banner:  bannerArt,
	}

	// We use "index.html" because that is the filename in /templates
	err = app.Templates.ExecuteTemplate(w, "index.html", data)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func errorHandler(code int, app *Application, w http.ResponseWriter) {
	w.WriteHeader(code)
	msg := ""

	switch code {
	case http.StatusNotFound:
		msg = strconv.Itoa(http.StatusNotFound) + " Not Found"
	case http.StatusInternalServerError:
		msg = strconv.Itoa(http.StatusInternalServerError) + " Internal Server Error"
	case http.StatusBadRequest:
		msg = strconv.Itoa(http.StatusBadRequest) + " Bad Request"
	}

	data := models.PageData{
		Title:   "OOPS...",
		Message: msg,
	}

	// We use "error.html" because that is the filename in /templates
	err := app.Templates.ExecuteTemplate(w, "error.html", data)
	if err != nil {
		log.Printf("Template execution error: %v", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}
