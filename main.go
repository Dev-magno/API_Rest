package main

import (
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	router := mux.NewRouter()

	// Rotas
	router.HandleFunc("/api/clients", getClients).Methods("GET")
	router.HandleFunc("/api/clients/{id}", getClient).Methods("GET")
	router.HandleFunc("/api/clients", createClients).Methods("POST")
	router.HandleFunc("/api/clients/{id}", updateClients).Methods("PUT")
	router.HandleFunc("/api/clients/{id}", deleteClients).Methods("DELETE")

	log.Fatal(http.ListenAndServe(":8000", router))
}
