package main

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"
)

type ShortLink struct {
	ID          string    `json:"id"`
	OriginalURL string    `json:"original_url"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateRequest struct {
	OriginalURL string `json:"original_url"`
}

type CreateResponse struct {
	ID       string `json:"id"`
	ShortURL string `json:"short_url"`
}

var (
	store   = make(map[string]ShortLink)
	urlToID = make(map[string]string)
	mu      sync.RWMutex
	chars   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
)

func generateCode() string {
	b := make([]byte, 8)
	rand.Read(b)
	for i := range b {
		b[i] = chars[b[i]%byte(len(chars))]
	}
	return string(b)
}

func main() {
	mux := http.NewServeMux()

	// POST /api/shortlinks - Create a short link
	mux.HandleFunc("POST /api/shortlinks", handleCreate)

	// GET /api/shortlinks/{id} - Retrieve details
	mux.HandleFunc("GET /api/shortlinks/{id}", handleGetDetails)

	// GET /shortlinks/{id} - Public redirect
	mux.HandleFunc("GET /shortlinks/{id}", handleRedirect)

	port := ":8080"
	fmt.Printf("URL Shortener service starting on %s\n", port)
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatal(err)
	}
}

func handleCreate(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	if _, err := url.ParseRequestURI(req.OriginalURL); err != nil {
		http.Error(w, "Invalid URL", http.StatusBadRequest)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if id, exists := urlToID[req.OriginalURL]; exists {
		respondJSON(w, http.StatusOK, CreateResponse{
			ID:       id,
			ShortURL: fmt.Sprintf("http://localhost:8080/shortlinks/%s", id),
		})
		return
	}

	id := generateCode()

	link := ShortLink{
		ID:          id,
		OriginalURL: req.OriginalURL,
		CreatedAt:   time.Now().UTC(),
	}

	store[id] = link
	urlToID[req.OriginalURL] = id

	respondJSON(w, http.StatusCreated, CreateResponse{
		ID:       id,
		ShortURL: fmt.Sprintf("http://localhost:8080/shortlinks/%s", id),
	})
}

func handleGetDetails(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}

	mu.RLock()
	link, exists := store[id]
	mu.RUnlock()

	if !exists {
		http.Error(w, "Short link not found", http.StatusNotFound)
		return
	}

	respondJSON(w, http.StatusOK, link)
}

func handleRedirect(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "ID is required", http.StatusBadRequest)
		return
	}

	mu.RLock()
	link, exists := store[id]
	mu.RUnlock()

	if !exists {
		http.Error(w, "Short link not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, link.OriginalURL, http.StatusFound)
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
