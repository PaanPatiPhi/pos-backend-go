package handler

import (
	"pos-backend-go/internal/dto"
	"pos-backend-go/internal/repository"

	"github.com/gin-gonic/gin"
)

func GetAllStores(c *gin.Context) {
	store, err := repository.GetAllStores()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, store)
}

func GetStoreByID(c *gin.Context) {
	id := c.Param("id")
	store, err := repository.GetStoreByID(id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, store)
}

func CreateStoreHandler(c *gin.Context) {
	var store dto.CreateStoreRequest
	if err := c.ShouldBindJSON(&store); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	storeResponse, err := repository.CreateStore(store)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, storeResponse)
}

func UpdateStoreHandler(c *gin.Context) {
	id := c.Param("id")
	var store dto.CreateStoreRequest
	if err := c.ShouldBindJSON(&store); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err := repository.UpdateStore(id, store)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "Store updated successfully"})
}
