package deepseek

import (
	"aiops-agent/internal/domain/llm"
	"aiops-agent/pkg/parse"
	"errors"
	"fmt"
)

func toChatResponse(resp ChatResponse) (*llm.ChatResponse, error) {
	var choice Choice
	if len(resp.Choices) == 0 {
		return nil, fmt.Errorf("deepseek response contains no choices")
	}
	choice = resp.Choices[0]

	res := &llm.ChatResponse{
		ID:           resp.ID,
		Provider:     "deepseek",
		CreatedAt:    parse.ParseTimestampToTime(resp.Created),
		Model:        resp.Model,
		FinishReason: choice.FinishReason,
		Message: llm.Message{
			Role:    choice.Message.Role,
			Content: choice.Message.Content,
		},
		Usage: llm.TokenUsage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
	}

	return res, nil
}

func toChatRequest(req *llm.ChatRequest) (*ChatRequest, error) {
	if req == nil {
		return nil, errors.New("chat request cannot be nil")
	}

	if len(req.Messages) == 0 {
		return nil, errors.New("messages cannot be empty")
	}

	messages := make([]Message, len(req.Messages))

	for i, m := range req.Messages {
		messages[i] = Message{
			Role:    m.Role,
			Content: m.Content,
		}
	}

	res := &ChatRequest{
		Model:    req.Model,
		Messages: messages,
		Stream:   false,
	}

	return res, nil
}
