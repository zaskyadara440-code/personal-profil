package main

import (
	"embed"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"os"
)

//go:embed templates/*.html static/*
var files embed.FS

type Link struct {
	Label string
	URL   string
}

type Project struct {
	Title string
	Desc  string
	URL   string
}

type Profile struct {
	Name     string
	Role     string
	Initials string
	About    string
	Skills   []string
	Projects []Project
	Links    []Link
}

func newProfile() Profile {
	return Profile{
		Name:     "zaskya dara mirza",
		Role:     "Go Learner & Aspiring Backend Developer",
		Initials: "RAP",
		About:    "Halo! Saya sedang belajar Go dan membangun project backend menggunakan Go.",

		Skills: []string{
			"Go",
			"HTML",
			"CSS",
			"Git",
			"Linux",
			"REST API",
		},

		Projects: []Project{
			{
				Title: "Chat Server TCP",
				Desc:  "Server chat sederhana menggunakan goroutine dan channel.",
				URL:   "https://github.com/username/chat-server",
			},
			{
				Title: "Todo CLI",
				Desc:  "Aplikasi command line untuk mencatat tugas.",
				URL:   "https://github.com/username/todo-cli",
			},
		},

		Links: []Link{
			{
				Label: "GitHub",
				URL:   "https://github.com/username",
			},
			{
				Label: "LinkedIn",
				URL:   "https://linkedin.com/in/username",
			},
			{
				Label: "Email",
				URL:   "mailto:email@example.com",
			},
		},
	}
}

func main() {
	tmpl := template.Must(
		template.ParseFS(files, "templates/*.html"),
	)

	profile := newProfile()

	mux := http.NewServeMux()

	// Welcome Page
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		err := tmpl.ExecuteTemplate(w, "welcome.html", nil)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	})

	// About Page
	mux.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		err := tmpl.ExecuteTemplate(w, "about.html", profile)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
	})

	// Static files
	staticFS, err := fs.Sub(files, "static")
	if err != nil {
		log.Fatal(err)
	}

	mux.Handle(
		"/static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.FS(staticFS)),
		),
	)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server running on http://localhost:%s", port)

	log.Fatal(http.ListenAndServe(":"+port, mux))
}
