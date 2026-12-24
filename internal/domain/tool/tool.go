package tool

import (
	"aiops-agent/internal/domain/llm"
	"context"
	"encoding/json"
)

type Tool interface {
	Name() string
	Description() string
	Definition() llm.ToolDefinition
	Execute(ctx context.Context, arguments json.RawMessage) (string, error)
}
