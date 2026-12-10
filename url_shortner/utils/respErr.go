package utils

import (
	"encoding/json"
	"log"
	"net/http"
)

func SendErrResponse(w http.ResponseWriter, code int, message string) {
	if code > 499 {
		log.Println("something went wrong", message)
	}

	type ErrResp struct {
		Error string `json:"error"`
	}

	JSONRespSend(w, code, ErrResp{
		Error: message,
	})
}

func JSONRespSend(w http.ResponseWriter, code int, payload any) {
	data, err := json.Marshal(payload)
	if err != nil {
		log.Println("error in json resp send", err)
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	w.Write(data)
}
