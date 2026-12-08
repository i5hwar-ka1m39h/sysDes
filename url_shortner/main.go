package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load(".env")
	if err != nil {
		log.Panicln("error while loading env", err)
	}

	port := os.Getenv("PORT")
	fmt.Println("the server is listening on port", port)

	http.HandleFunc("/health", handlehealth)
	err = http.ListenAndServe(":"+port, nil)
	if err != nil {
		log.Panicln("error while starting the server", err)
	}
}

type HealthReps struct {
	Status  string `json:"status"`
	Message string `json:"message"`
}

func handlehealth(w http.ResponseWriter, r *http.Request) {
	response := HealthReps{
		Status:  "OK",
		Message: "the server is healty",
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(response); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
