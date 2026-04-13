package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestURLShortener(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/shortlinks", handleCreate)
	mux.HandleFunc("GET /api/shortlinks/{id}", handleGetDetails)
	mux.HandleFunc("GET /shortlinks/{id}", handleRedirect)

	// 1. Create a short link
	originalURL := "https://www.google.com"
	reqBody, _ := json.Marshal(CreateRequest{OriginalURL: originalURL})
	req := httptest.NewRequest("POST", "/api/shortlinks", bytes.NewBuffer(reqBody))
	rr := httptest.NewRecorder()

	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("expected status 201, got %v", rr.Code)
	}

	var res CreateResponse
	json.Unmarshal(rr.Body.Bytes(), &res)

	if res.ID == "" {
		t.Error("expected non-empty ID")
	}
	if !strings.Contains(res.ShortURL, res.ID) {
		t.Errorf("ShortURL %s should contain ID %s", res.ShortURL, res.ID)
	}

	shortID := res.ID

	// 2. Retrieve details
	req = httptest.NewRequest("GET", "/api/shortlinks/"+shortID, nil)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200, got %v", rr.Code)
	}

	var details ShortLink
	json.Unmarshal(rr.Body.Bytes(), &details)

	if details.OriginalURL != originalURL {
		t.Errorf("expected original URL %s, got %s", originalURL, details.OriginalURL)
	}

	// 3. Test Redirect
	req = httptest.NewRequest("GET", "/shortlinks/"+shortID, nil)
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusFound {
		t.Errorf("expected status 302, got %v", rr.Code)
	}
	if rr.Header().Get("Location") != originalURL {
		t.Errorf("expected location %s, got %s", originalURL, rr.Header().Get("Location"))
	}

	// 4. Test Bonus: Duplicate URL
	req = httptest.NewRequest("POST", "/api/shortlinks", bytes.NewBuffer(reqBody))
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected status 200 for duplicate, got %v", rr.Code)
	}
	var res2 CreateResponse
	json.Unmarshal(rr.Body.Bytes(), &res2)
	if res2.ID != shortID {
		t.Errorf("expected same ID %s for duplicate URL, got %s", shortID, res2.ID)
	}

	// 5. Test Invalid URL
	badReqBody, _ := json.Marshal(CreateRequest{OriginalURL: "not-a-url"})
	req = httptest.NewRequest("POST", "/api/shortlinks", bytes.NewBuffer(badReqBody))
	rr = httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("expected status 400 for bad URL, got %v", rr.Code)
	}
}
