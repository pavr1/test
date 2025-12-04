package http_handler

import (
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"test/src/database/postgres"
	"test/src/models"
	"test/src/validations"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

type httpHandler struct {
	dbHandler *postgres.Handler
	log       log.Logger
}

func NewHTTPHandler(dbHandler *postgres.Handler, log log.Logger) *httpHandler {
	return &httpHandler{
		dbHandler: dbHandler,
		log:       log,
	}
}

func (h *httpHandler) InsertEvent(w http.ResponseWriter, r *http.Request) {
	event := models.Event{}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Error("Unable to read request body: ", err)
		http.Error(w, "Unable to read request body", http.StatusBadRequest)
		return
	}
	err = json.Unmarshal(body, &event)
	if err != nil {
		log.Error("Invalid JSON payload: ", err)
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	result, detail := validations.IsValidRequest(event)
	if !result {
		log.Error("Rerquest Validation failed: ", detail)
		http.Error(w, detail, http.StatusBadRequest)
		return
	}

	err = h.dbHandler.InsertEvent(event)
	if err != nil {
		log.Error("Error inserting event: ", err)
		http.Error(w, "Error inserting event", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *httpHandler) ListEvents(w http.ResponseWriter, r *http.Request) {
	events, err := h.dbHandler.ListEvents()
	if err != nil {
		log.Error("Error fetching events: ", err)
		http.Error(w, "Error fetching events", http.StatusInternalServerError)
		return
	}

	response, err := json.Marshal(events)
	if err != nil {
		log.Error("Error marshalling events: ", err)
		http.Error(w, "Error processing events", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(response)
}

func (h *httpHandler) ListEvent(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()
	eventIDStr := queryParams.Get("id")
	if eventIDStr == "" {
		log.Error("Event ID is required")
		http.Error(w, "Event ID is required", http.StatusBadRequest)
		return
	}

	uuid, err := uuid.Parse(eventIDStr)
	if err != nil {
		log.Error("Invalid Event ID format: ", err)
		http.Error(w, "Invalid Event ID format", http.StatusBadRequest)
		return
	}

	event, err := h.dbHandler.ListEvent(uuid)
	if err != nil {
		if err == sql.ErrNoRows {
			http.Error(w, "Event not found", http.StatusNotFound)
			return
		}

		log.Error("Error fetching event: ", err)
		http.Error(w, "Error fetching event", http.StatusInternalServerError)
		return
	}

	response, err := json.Marshal(event)
	if err != nil {
		log.Error("Error marshalling events: ", err)
		http.Error(w, "Error processing events", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(response)
}
