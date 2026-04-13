package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type Registration struct {
	EventDate string `json:"eventDate"`
	Tickets   int    `json:"tickets"`
	Accepted  bool   `json:"accepted"`
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var reg Registration
	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if reg.Tickets < 1 || reg.Tickets > 5 {
		http.Error(w, "Tickets must be between 1 and 5", http.StatusBadRequest)
		return
	}

	if !reg.Accepted {
		http.Error(w, "Terms must be accepted", http.StatusBadRequest)
		return
	}

	response := map[string]string{
		"message": "Registration successful",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.Handle("/", http.FileServer(http.Dir("./")))
	http.HandleFunc("/api/register", registerHandler)

	log.Println("Server running at http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
