package main

import (
	"home/tw-fardil/Documents/Fardil/Project/go-llm-agent-employee/handler/prompt"
	"log"
	"net/http"
	"os"
)

func main() {
	// Serve static files for SPA (frontend)
	spaDir := "./frontend" // Change if your SPA is elsewhere
	fs := http.FileServer(http.Dir(spaDir))
	http.Handle("/", fs)

	// API endpoint for prompt
	http.HandleFunc("/api/prompt", prompt.HandlePrompt)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	log.Printf("Server running on port %s", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}
