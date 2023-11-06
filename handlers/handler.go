package handlers

import (
	"ascii-art-web/asciifs"
	"net/http"
)

// Data is a struct that will be sent as a respond
type Data struct {
	Output    string
	ErrorNum  int
	ErrorText string
}

func HomePageHandler(w http.ResponseWriter, r *http.Request) {

	d := Data{}

	if r.URL.Path != "/" {
		d.ErrorNum = 404
		d.ErrorText = "Page Not Found"
		w.WriteHeader(404)
		errorHandler(w, r, d)
		return
	}

	// 	// Données pour le modèle
	data := map[string]interface{}{
		"Result": "",
	}
	AffichePage(w, r, "index.html", data)
}

func AsciiArtHandler(w http.ResponseWriter, r *http.Request) {
	// Récupérer les données du texte et de la bannière à partir du formulaire POST

	d := Data{}
	if r.Method == http.MethodPost {
		text := r.FormValue("text")
		banner := r.FormValue("banner")
		if text == "" {
			AffichePage(w, r, "index.html", "template obligatoire")
			return
		}

		// Utiliser la fonction Read pour lire le fichier de la bannière correspondante
		dict, err := asciifs.Read(banner + ".txt")
		if err != nil {
			// Gérer l'erreur ici (par exemple, renvoyer un message d'erreur à l'utilisateur)
			d.ErrorNum = 500
			d.ErrorText = "internal server error"
			w.WriteHeader(500)
			errorHandler(w, r, d)
			//http.Error(w, "Erreur lors de la lecture de la bannière", http.StatusInternalServerError)
			return
		}

		// Utiliser la fonction PrintArt pour générer l'ASCII art en utilisant le dictionnaire (dict)
		var result string
		asciifs.PrintArt(text, dict, &result)

		// Mettez à jour le modèle de données avec l'action pour le formulaire de téléchargement
		data := map[string]interface{}{
			"Result": result,
			"Action": "/download",
		}

		// Afficher le résultat sur la page d'accueil en utilisant le modèle HTML
		if result == "" {
			d.ErrorNum = 400
			d.ErrorText = "bad request"
			w.WriteHeader(400)
			errorHandler(w, r, d)
			return
		}
		AffichePage(w, r, "index.html", data)
	} else {
		d.ErrorNum = 405
		d.ErrorText = "Method not allowed"
		w.WriteHeader(405)
		errorHandler(w, r, d)
	}
}

func DownloadHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		result := r.FormValue("result")
		ExportText(w, result, "ascii_art.txt")
	} else {
		// Gérer les erreurs de méthode non autorisée ici
		d := Data{
			ErrorNum:  405,
			ErrorText: "Method not allowed",
		}
		w.WriteHeader(405)
		errorHandler(w, r, d)
	}
}
