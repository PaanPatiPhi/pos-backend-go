package store

import (
	"github.com/gin-gonic/gin"
)

func SetupStoreRoutes(r *gin.Engine) {
	api := r.Group("/stores")
	{
		api.GET("/", GetAllStoresHandler)
		api.GET("/:id", GetStoreByIDHandler)
		api.POST("/", CreateStoreHandler)
		api.PUT("/:id", UpdateStoreHandler)
	}
}
