package postgres

import (
	"database/sql"
	"fmt"
	"sync"
	"test/src/models"
	"time"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
)

const (
	host     = "localhost"
	port     = 5432
	user     = "postgres"
	password = "your-password"
	dbname   = "calhounio_demo"
)

type Handler struct {
	log              log.Logger
	connectionString string
}

var mux = &sync.Mutex{}

// NewHandler creates a new instance of Handler
func NewHandler(log log.Logger) *Handler {
	return &Handler{
		log: log,
		connectionString: fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
			host, port, user, password, dbname),
	}
}

func (h *Handler) InsertEvent(event models.Event) error {
	db, err := h.connect()
	if err != nil {
		return err
	}

	event.Id = uuid.New()
	event.CreatedAt = time.Now().Unix()

	mux.Lock()
	defer mux.Unlock()
	_, err = db.Exec("INSERT INTO events (id, title, description, start_time, end_time, created_at) VALUES ($1, $2, $3, $4, $5, $6)",
		event.Id, event.Title, event.Description, event.StartTime, event.EndTime, event.CreatedAt)

	if err != nil {
		log.Error("Error inserting event: ", err)
		return err
	}

	return nil
}

func (h *Handler) ListEvents() ([]models.Event, error) {
	db, err := h.connect()
	if err != nil {
		return []models.Event{}, err
	}

	mux.Lock()
	defer mux.Unlock()

	rows, err := db.Query("SELECT id, title, description, start_time, end_time, created_at FROM events")
	if err != nil {
		log.Error("Error querying events: ", err)
		return nil, err
	}
	defer rows.Close()

	var events []models.Event
	for rows.Next() {
		var event models.Event
		err := rows.Scan(&event.Id, &event.Title, &event.Description, &event.StartTime, &event.EndTime, &event.CreatedAt)
		if err != nil {
			log.Error("Error scanning event row: ", err)
			return nil, err
		}
		events = append(events, event)
	}

	return events, nil
}

func (h *Handler) ListEvent(eventID uuid.UUID) (*models.Event, error) {
	db, err := h.connect()
	if err != nil {
		return nil, err
	}

	mux.Lock()
	defer mux.Unlock()

	row := db.QueryRow("SELECT id, title, description, start_time, end_time, created_at FROM events WHERE id = $1", eventID)
	var event models.Event
	err = row.Scan(&event.Id, &event.Title, &event.Description, &event.StartTime, &event.EndTime, &event.CreatedAt)
	if err != nil {
		log.Error("Error scanning event row: ", err)
		return nil, err
	}

	return &event, nil
}

func (h *Handler) connect() (*sql.DB, error) {
	db, err := sql.Open("postgres", h.connectionString)
	if err != nil {
		log.Error("Error opening db connection: ", err)
		return nil, err
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Error("Error pinging db: ", err)
		return nil, err
	}

	return db, nil
}
