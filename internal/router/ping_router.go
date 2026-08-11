package router

import (
	"pos-backend-go/internal/handler"

	"github.com/gin-gonic/gin"
)

func SetupPingRouter(r *gin.Engine) {
	r.GET("/ping", handler.Ping)
}
