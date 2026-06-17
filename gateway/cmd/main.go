package main

import (
	"net/http"
)

func main() {
	// r := mux.NewRouter()
	// r.HandleFunc("/api/register", handler.RegisterFunc)
	http.ListenAndServe(":8080", nil)
}
