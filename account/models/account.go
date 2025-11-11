package models

import "github.com/google/uuid"

type Account struct {
	ID       uuid.UUID `json:"id" gorm:"type:uuid;default:gen_random_uuid()"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	Password string    `json:"password"`
}