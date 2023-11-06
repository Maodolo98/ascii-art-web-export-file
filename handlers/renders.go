package handlers

import (
	"html/template"
	"net/http"
	"strconv"
)

func errorHandler(w http.ResponseWriter, r *http.Request, d Data) {
	// Compiler le modèle HTML
	t, err := template.ParseFiles("./htmltemplate/error.html")
	if err != nil {
		http.Error(w, "Erreur lors de la génération de", http.StatusInternalServerError)
		return
	}

	// Exécuter le modèle HTML en utilisant les données et écrire la réponse HTTP
	if err := t.Execute(w, d); err != nil {
		http.Error(w, "Erreur lors de l'écriture de la réponse", http.StatusInternalServerError)
		return
	}
}

func AffichePage(w http.ResponseWriter, r *http.Request, page string, d interface{}) {

	path := "./htmltemplate/" + page
	t, err := template.ParseFiles(path)
	if err != nil {
		http.Error(w, "Erreur lors de la génération de", http.StatusInternalServerError)
		return
	}

	// Exécuter le modèle HTML en utilisant les données et écrire la réponse HTTP
	if err := t.Execute(w, d); err != nil {
		http.Error(w, "--------Erreur champs de texte obligatoire-------", http.StatusInternalServerError)
		return
	}
}

func ExportText(w http.ResponseWriter, textContent string, filename string) {
	w.Header().Set("Content-Disposition", "atachement; filename="+filename)
	w.Header().Set("Content-Type", "text/plain")
	w.Header().Set("Content-Length", strconv.Itoa(len(textContent)))

	w.WriteHeader(http.StatusOK)
	_, err := w.Write([]byte(textContent))
	if err != nil {
		http.Error(w, "Erreur lors de l'écriture de la réponse", http.StatusInternalServerError)
		return
	}
}
