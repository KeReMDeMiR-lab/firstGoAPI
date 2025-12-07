package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func HandleClientProfile(w http.ResponseWriter, r *http.Request){
	log.Println("We are in the handleClientProfile function")
	switch r.Method{
		case http.MethodGet:
			GetClientProfile(w, r)
		case http.MethodPatch:
			UpdateClientProfile(w, r)
		default:
			http.Error(w, "Method not allowed!", http.StatusMethodNotAllowed)
	}
}

func GetClientProfile(w http.ResponseWriter, r *http.Request){
	clientProfile := r.Context().Value("clientProfile").(ClientProfile)
	w.Header().Set("Content-Type", "application/json")

	response := ClientProfile{
		Email: clientProfile.Email,
		Name: clientProfile.Name,
		Id: clientProfile.Id,
	}
	json.NewEncoder(w).Encode(response)
}

func UpdateClientProfile(w http.ResponseWriter, r *http.Request){
	clientProfile := r.Context().Value("clientProfile").(ClientProfile)

	var payloadData ClientProfile
	if err := json.NewDecoder(r.Body).Decode(&payloadData); err !=nil {
		http.Error(w, "Something wrong with the payload", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	clientProfile.Email = payloadData.Email
	clientProfile.Name = payloadData.Name
	database[clientProfile.Id] = clientProfile

	w.WriteHeader(http.StatusOK)
	

}