package store

type CreateStoreRequest struct {
	Name         string `json:"name" binding:"required"`
	BusinessType string `json:"business_type" binding:"required"`
}

type StoreResponse struct {
	ID           string `json:"id" db:"id"`
	Name         string `json:"name" db:"name"`
	BusinessType string `json:"business_type" db:"business_type"`
	CreatedAt    string `json:"created_at" db:"created_at"`
	UpdatedAt    string `json:"updated_at" db:"updated_at"`
}
