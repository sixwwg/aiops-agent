package router

import (
	"aiops-agent/internal/interfaces/handler"

	"github.com/gin-gonic/gin"
)

func NewRouter(chatHandler *handler.ChatHandler) *gin.Engine {
	// 创建 Gin 引擎
	router := gin.Default()

	// 注册 API 路由
	api := router.Group("/api/v1")
	{
		api.POST("/chat", chatHandler.Chat)
	}

	return router
}
