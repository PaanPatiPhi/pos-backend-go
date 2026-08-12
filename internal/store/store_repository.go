package store

import (
	"pos-backend-go/internal/database"
)

func GetAllStores() ([]StoreResponse, error) {
	var stores []StoreResponse
	query := "SELECT * FROM stores"
	err := database.DB.Select(&stores, query)
	if err != nil {
		return nil, err
	}

	return stores, nil
}

func GetStoreByID(id string) (StoreResponse, error) {
	var store StoreResponse
	query := "SELECT * FROM stores WHERE id = $1"
	err := database.DB.Get(&store, query, id)
	if err != nil {
		return StoreResponse{}, err
	}
	return store, nil
}

func CreateStore(store CreateStoreRequest) (StoreResponse, error) {
	var storeResponse StoreResponse
	query := "INSERT INTO stores (name, business_type) VALUES ($1, $2) RETURNING *"
	err := database.DB.Get(&storeResponse, query, store.Name, store.BusinessType)
	if err != nil {
		return StoreResponse{}, err
	}
	return storeResponse, nil
}

func UpdateStore(id string, store CreateStoreRequest) error {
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
