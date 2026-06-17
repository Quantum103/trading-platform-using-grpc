package main

import (
	"fmt"
	"net/http"

	handler "register/internal/handler"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()
	r.HandleFunc("/api/register", handler.RegisterFunc)
	fmt.Println("запуск")
	http.ListenAndServe(":8081", r)
}
