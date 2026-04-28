package main

import (
	"fmt"
	"net/http"
)

func main() {
	// Define the route
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello! You've reached your first Go Web Server.")
	})

	// Start the server
	fmt.Println("Server starting on :8080...")
	http.ListenAndServe(":8080", nil)
}