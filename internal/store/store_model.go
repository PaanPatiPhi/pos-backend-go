package store

import "github.com/google/uuid"

type BusinessType string

const (
	BusinessTypeRetail     BusinessType = "retail"
	BusinessTypeRestaurant BusinessType = "restaurant"
)

type Store struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
	BusinessType BusinessType `json:"business_type"`
}

