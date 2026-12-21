package handler

import (
	"aiops-agent/internal/application/chat"
	"aiops-agent/internal/interfaces/dto"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ChatHandler struct {
	chatService *chat.ChatService
}

func NewChatHandler(service *chat.ChatService) *ChatHandler {
	return &ChatHandler{
		chatService: service,
	}
}

func (ch *ChatHandler) Chat(c *gin.Context) {
	var data dto.ChatReqData

	// 1. 解析 JSON 请求体
	if err := c.ShouldBindJSON(&data); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请求参数格式错误",
		})
		return
	}

	// 2. 参数校验
	if data.Message == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "message 不能为空",
		})
		return
	}

	// 3. 调用应用层 Service
	input := chat.ChatInput{
		Model:   data.Model,
		Message: data.Message,
		UserID:  data.UserID,
		ChatID:  data.ChatID,
	}
	resp, err := ch.chatService.ChatByClient(c.Request.Context(), input)
	if err != nil {
		log.Printf("AI chat报错：%+v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "AI 对话请求失败",
		})
		return
	}

	// 4. 返回 JSON 响应
	c.JSON(http.StatusOK, gin.H{
		"message": resp.Message.Content,
		"model":   resp.Model,
	})
}
