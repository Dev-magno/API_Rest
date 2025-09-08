package main

import (
	"log"
	"net/http"

	"github.com/Dev-magno/API_Rest/handlers"
	"github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()

	// Rotas
	router.HandleFunc("/api/clients", handlers.GetClients).Methods("GET")
	router.HandleFunc("/api/clients/{id}", handlers.GetClient).Methods("GET")
	router.HandleFunc("/api/clients", handlers.CreateClients).Methods("POST")
	router.HandleFunc("/api/clients/{id}", handlers.UpdateClients).Methods("PUT")
	router.HandleFunc("/api/clients/{id}", handlers.DeleteClients).Methods("DELETE")

	log.Println("✅ API rodando em: http://localhost:8000")
	log.Println("📂 Endpoint de clientes: GET http://localhost:8000/api/clients")
	log.Fatal(http.ListenAndServe(":8000", router))
}
