package chat

import (
	"aiops-agent/internal/domain/agent"
	"aiops-agent/internal/domain/llm"
	"context"
)

type ChatService struct {
	engine *agent.AgentEngine
}

type ChatInput struct {
	Model   string
	Message string
	UserID  string
	ChatID  string
}

func NewChatService(engine *agent.AgentEngine) *ChatService {
	return &ChatService{
		engine: engine,
	}
}

func (chatS *ChatService) ChatByClient(
	ctx context.Context,
	input ChatInput,
) (*llm.ChatResponse, error) {

	messages := chatS.toMessages(input)

	_, content, err := chatS.engine.Run(ctx, messages)
	if err != nil {
		return nil, err
	}

	return &llm.ChatResponse{
		Message: llm.Message{
			Role:    "assistant",
			Content: content,
		},
	}, nil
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

func (chatS *ChatService) toMessages(input ChatInput) []llm.Message {
	return []llm.Message{
		{
			Role:    "user",
			Content: input.Message,
		},
	}
}
