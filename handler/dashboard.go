package handler

import (
	"fmt"
	"net/http"
)

func DashboardHandler(w http.ResponseWriter, r *http.Request) {
	apiKey := r.Header.Get("X-API-Key")

	if apiKey != "secret123" {
		http.Error(w, "Unauthorized - invalid API key", http.StatusUnauthorized)
		return
	}

	fmt.Fprint(w, "Welcome to your secure dashboard!")
}