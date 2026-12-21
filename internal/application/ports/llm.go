package ports

import (
	"aiops-agent/internal/domain/llm"
	"context"
)

/*
	具体llm client的契约定义
*/

type LLMClient interface {
	Chat(ctx context.Context, req llm.ChatRequest) (*llm.ChatResponse, error) // 输入问题，返回答案
}
