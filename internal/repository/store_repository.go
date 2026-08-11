package repository

import (
	"pos-backend-go/internal/database"
	"pos-backend-go/internal/dto"
)

func GetAllStores() ([]dto.StoreResponse, error) {
	var stores []dto.StoreResponse
	query := "SELECT * FROM stores"
	err := database.DB.Select(&stores, query)
	if err != nil {
		return nil, err
	}

	return stores, nil
}

func GetStoreByID(id string) (dto.StoreResponse, error) {
	var store dto.StoreResponse
	query := "SELECT * FROM stores WHERE id = $1"
	err := database.DB.Get(&store, query, id)
	if err != nil {
		return dto.StoreResponse{}, err
	}
	return store, nil
}

func CreateStore(store dto.CreateStoreRequest) (dto.StoreResponse, error) {
	var storeResponse dto.StoreResponse
	query := "INSERT INTO stores (name, business_type) VALUES ($1, $2) RETURNING *"
	err := database.DB.Get(&storeResponse, query, store.Name, store.BusinessType)
	if err != nil {
		return dto.StoreResponse{}, err
	}
	return storeResponse, nil
}

func UpdateStore(id string, store dto.CreateStoreRequest) error {
	if id == "" {
		return nil
	}
	query := "UPDATE stores SET name = $1, business_type = $2 WHERE id = $3"
	_, err := database.DB.Exec(query, store.Name, store.BusinessType, id)
	if err != nil {
		return err
	}
	return nil
}
