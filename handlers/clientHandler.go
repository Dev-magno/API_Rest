package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/Dev-magno/API_Rest/models"
	"github.com/gorilla/mux"
)

var clients = []models.Client{}

// lista todos os clientes
func GetClients(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clients)
}

// Busca um cliente por ID
func GetClient(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	for _, client := range clients {
		if client.ID == id {
			json.NewEncoder(w).Encode(client)
			return
		}
	}
	http.NotFound(w, r)

}

// Cria um cliente
func CreateClients(w http.ResponseWriter, r *http.Request) {
	var newClient models.Client
	if err := json.NewDecoder(r.Body).Decode(&newClient); err != nil {
		http.Error(w, "Erro ao decodificar JSON", http.StatusBadRequest)
		return
	}

	newClient.ID = len(clients) + 1
	clients = append(clients, newClient)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(newClient)
}

// Atualizar clientes
func UpdateClients(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	id, _ := strconv.Atoi(params["id"])
	for i, client := range clients {
		if client.ID == id {
			json.NewDecoder(r.Body).Decode(&clients[i])
			clients[i].ID = id
			json.NewEncoder(w).Encode(clients[i])
			return
		}
	}
	http.NotFound(w, r)
}

// Deletar cliente
func DeleteClients(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	idStr := params["id"]

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID inválido", http.StatusBadRequest)
		return
	}

	for i, client := range clients {
		if client.ID == id {
			clients = append(clients[:i], clients[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Cliente não encontrado", http.StatusNotFound)
}
