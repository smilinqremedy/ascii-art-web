package handlers

import (
	"html/template"
	"net/http"

	"ascii-art-web/services"
)

func AsciiHandler(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	text := r.FormValue("text")
	banner := r.FormValue("banner")

	result, err := services.GenerateASCII(text, banner)
	if err != nil {

		switch err.Error() {

		case "invalid banner":
			http.Error(w, err.Error(), http.StatusBadRequest)

		case "banner not found":
			http.Error(w, err.Error(), http.StatusNotFound)

		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}

		return
	}

	tmpl, err := template.ParseFiles("templates/index.html")
	if err != nil {
		http.Error(w, "template not found", http.StatusNotFound)
		return
	}

	data := PageData{
		Result: result,
	}

	tmpl.Execute(w, data)
}