package models

import (
	"github.com/google/uuid"
)

type Event struct {
	Id          uuid.UUID `json:"id"`
	Title       string    `json:"title"`        //max 200 characters
	Description string    `json: "description"` //optional
	StartTime   int64     `json:"start_time"`   //unix timestamp
	EndTime     int64     `json:"end_time"`     //unix timestamp
	CreatedAt   int64     `json:"created_at"`   //unix timestamp
}
