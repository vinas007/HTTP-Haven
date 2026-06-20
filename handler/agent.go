package handler

import (
	"fmt"
	"net/http"
)

func AgentHandler(w http.ResponseWriter, r *http.Request) {
	userAgent := r.Header.Get("User-Agent")

	if userAgent == "" {
		userAgent = "Unknown client"
	}

	fmt.Fprintf(w, "You are visiting us using: %s", userAgent)
}