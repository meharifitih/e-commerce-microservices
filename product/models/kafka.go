package models

import "github.com/google/uuid"

type EventData struct {
	ID          *uuid.UUID `json:"product_id"`
	Name        *string    `json:"name"`
	Description *string    `json:"description"`
	Price       *float64   `json:"price"`
	AccountId   *string    `json:"accountId"`
}

type Event struct {
	Type string    `json:"type"`
	Data EventData `json:"data"`
}
