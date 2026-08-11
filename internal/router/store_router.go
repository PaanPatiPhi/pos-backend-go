package router

import (
	"pos-backend-go/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupStoreRoutes(r *gin.Engine) {
	api := r.Group("/stores")
	{
		api.GET("/", handler.GetAllStores)
		api.GET("/:id", handler.GetStoreByID)
		api.POST("/", handler.CreateStoreHandler)
		api.PUT("/:id", handler.UpdateStoreHandler)
	}
}
