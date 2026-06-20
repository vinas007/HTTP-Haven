package main

import (
	"fmt"
	"net/http"

	"HTTP-Haven/handler"
)

func main() {
	http.HandleFunc("/ping", handler.PingHandler)
	http.HandleFunc("/hello", handler.HelloHandler)
	http.HandleFunc("/count", handler.CountHandler)
	http.HandleFunc("/calculate", handler.CalculateHandler)
	http.HandleFunc("/agent", handler.AgentHandler)
	http.HandleFunc("/dashboard", handler.DashboardHandler)
	http.HandleFunc("/legacy", handler.LegacyHandler)
	http.HandleFunc("/v2", handler.V2Handler)

	fmt.Println("Server running on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println("Error:", err)
	}
}