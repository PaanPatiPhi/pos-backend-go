package auth

import "github.com/gin-gonic/gin"


func SetupAuthRoutes(router *gin.Engine, authHandler *AuthHandler) {
	authGroup := router.Group("/auth")
	{
		authGroup.POST("/signup", authHandler.SignUpHandler)
		authGroup.POST("/login", authHandler.LoginHandler)
	}
}
