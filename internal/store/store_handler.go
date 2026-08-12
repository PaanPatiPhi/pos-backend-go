package store

import (
	"github.com/gin-gonic/gin"
)

func GetAllStoresHandler(c *gin.Context) {
	store, err := GetAllStores()
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, store)
}

func GetStoreByIDHandler(c *gin.Context) {
	id := c.Param("id")
	store, err := GetStoreByID(id)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, store)
}

func CreateStoreHandler(c *gin.Context) {
	var store CreateStoreRequest
	if err := c.ShouldBindJSON(&store); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	storeResponse, err := CreateStore(store)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(201, storeResponse)
}

func UpdateStoreHandler(c *gin.Context) {
	id := c.Param("id")
	var store CreateStoreRequest
	if err := c.ShouldBindJSON(&store); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}
	err := UpdateStore(id, store)
	if err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}
	c.JSON(200, gin.H{"message": "Store updated successfully"})
}
