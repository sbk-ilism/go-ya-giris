package main

import (
	"html/template"
	"log"
	"net/http"
)

// PageData defines the structure of the data passed to the template
type PageData struct {
	Title   string
	Heading string
	Items   []string
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Define your inline HTML template (or use template.ParseFiles)
	const tpl = `
	<!DOCTYPE html>
	<html>
	<head>
		<title>{{.Title}}</title>
	</head>
	<body>
		<h1>{{.Heading}}</h1>
		<ul>
		{{range .Items}}
			<li>{{.}}</li>
		{{else}}
			<li>No items found.</li>
		{{end}}
		</ul>
	</body>
	</html>`

	// 2. Parse the template text
	t, err := template.New("webpage").Parse(tpl)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// 3. Create mockup data
	data := PageData{
		Title:   "Home Page",
		Heading: "Welcome to my Go Web App!",
		Items:   []string{"Go Modules", "HTML Templates", "Concurrency"},
	}

	// 4. Execute the template and pass data to the writer
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.Execute(w, data); err != nil {
		log.Printf("Template execution error: %v", err)
	}
}

func main() {
	// Register the route handler
	http.HandleFunc("/", homeHandler)

	// Start the server on port 8080
	log.Println("Server starting on http://localhost:8080...")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
