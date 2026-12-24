package tool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"aiops-agent/internal/domain/llm"
)

type MemoryUsageTool struct{}

func NewMemoryUsageTool() *MemoryUsageTool {
	return &MemoryUsageTool{}
}

// Name 返回工具名称
func (t *MemoryUsageTool) Name() string {
	return "get_memory_usage"
}

// Description 返回工具描述
func (t *MemoryUsageTool) Description() string {
	return "查询指定主机当前内存使用情况"
}

// Definition 返回工具定义，供 LLM Function Calling 使用
func (t *MemoryUsageTool) Definition() llm.ToolDefinition {
	parameters := json.RawMessage(`{
		"type": "object",
		"properties": {
			"hostname": {
				"type": "string",
				"description": "目标主机名称"
			}
		},
		"required": ["hostname"],
		"additionalProperties": false
	}`)

	return llm.ToolDefinition{
		Type: "function",
		Function: llm.FunctionDefinition{
			Name:        t.Name(),
			Description: t.Description(),
			Parameters:  parameters,
		},
	}
}

// MemoryUsageArgs 定义工具执行参数
type MemoryUsageArgs struct {
	Hostname string `json:"hostname"`
}

// MemoryUsageResult 定义工具执行结果
type MemoryUsageResult struct {
	Hostname    string  `json:"hostname"`
	TotalMemory float64 `json:"total_memory_gb"`
	UsedMemory  float64 `json:"used_memory_gb"`
	FreeMemory  float64 `json:"free_memory_gb"`
	Usage       float64 `json:"usage"`
	Unit        string  `json:"unit"`
}

// Execute 执行内存使用率查询
func (t *MemoryUsageTool) Execute(
	ctx context.Context,
	arguments json.RawMessage,
) (string, error) {
	// 1. 检查上下文是否已取消
	if err := ctx.Err(); err != nil {
		return "", err
	}

	// 2. 解析参数
	var args MemoryUsageArgs

	if err := json.Unmarshal(arguments, &args); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}

	// 3. 校验参数
	if args.Hostname == "" {
		return "", errors.New("hostname cannot be empty")
	}

	// 4. 模拟查询内存使用情况
	result := MemoryUsageResult{
		Hostname:    args.Hostname,
		TotalMemory: 32,
		UsedMemory:  24,
		FreeMemory:  8,
		Usage:       75,
		Unit:        "%",
	}

	// 5. 序列化执行结果
	output, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("marshal memory usage result failed: %w", err)
	}

	return string(output), nil
}
