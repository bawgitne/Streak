package initialize

import (
	"github.com/bawgitne/Streak/internal/controller"
	"github.com/bawgitne/Streak/internal/middlewares"
	"github.com/gin-gonic/gin"
)

func InitRouter() *gin.Engine {
	r := gin.Default()
	r.Use(middlewares.AuthenMiddleware())
	apiV1 := r.Group("/api/v1")
	{
		// Đăng ký route cho việc xác thực
		authGroup := apiV1.Group("/auth")
		{
			authGroup.POST("/facebook/callback", controller.NewUserController().FacebookAuthCallback)
		}
	}
	return r
}
