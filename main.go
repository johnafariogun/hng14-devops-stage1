package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"
)

// Response structures
type MessageResponse struct {
	Message string `json:"message"`
}

type MeResponse struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Github string `json:"github"`
}

func main() {
	mux := http.NewServeMux()

	// GET /
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(MessageResponse{Message: "API is running"})
	})

	// GET /health
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(MessageResponse{Message: "healthy"})
	})

	// GET /me
	mux.HandleFunc("/me", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(MeResponse{
			Name:   "John Afariogun", 
			Email:  "afariogun.john2002@gmail.com", // 
			Github: "https://github.com/johnafariogun", // 
		})
	})

	server := &http.Server{
		Addr:         ":8000", // Run on internal port
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	log.Println("Server starting on port 8000...")
	log.Fatal(server.ListenAndServe())
}
