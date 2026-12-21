package chat

import (
	"aiops-agent/internal/application/ports"
	"aiops-agent/internal/domain/llm"
	"context"
)

type ChatService struct {
	client ports.LLMClient
}

type ChatInput struct {
	Model   string
	Message string
	UserID  string
	ChatID  string
}

func NewChatService(client ports.LLMClient) *ChatService {
	return &ChatService{
		client: client,
	}
}

func (chatS *ChatService) ChatByClient(
	ctx context.Context,
	input ChatInput,
) (*llm.ChatResponse, error) {

	req := chatS.toLLMChatRequest(input)

	resp, err := chatS.client.Chat(ctx, req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

func (chatS *ChatService) toLLMChatRequest(input ChatInput) llm.ChatRequest {
	// todo 通过chatID+userID找到历史Message

	res := llm.ChatRequest{
		Model: input.Model,
		Messages: []llm.Message{{
			Role:    "user",
			Content: input.Message,
		}},
	}

	return res
}
