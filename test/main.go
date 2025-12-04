package main

import (
	"net/http"
	"test/src/database/postgres"
	"test/src/http_handler"

	log "github.com/sirupsen/logrus"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()
	db := postgres.NewHandler(log.Logger{})
	httpHandler := http_handler.NewHTTPHandler(db, log.Logger{})

	r.HandleFunc("/events", httpHandler.InsertEvent).Methods("POST")
	r.HandleFunc("/events", httpHandler.ListEvents).Methods("GET")
	r.HandleFunc("/events/{id}", httpHandler.ListEvent).Methods("GET")
	http.Handle("/", r)
}
