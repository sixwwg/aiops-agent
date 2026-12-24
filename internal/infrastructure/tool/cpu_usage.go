package tool

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"aiops-agent/internal/domain/llm"
)

type CPUUsageTool struct{}

func NewCPUUsageTool() *CPUUsageTool {
	return &CPUUsageTool{}
}

// Name 返回工具名称
func (t *CPUUsageTool) Name() string {
	return "get_cpu_usage"
}

// Description 返回工具描述
func (t *CPUUsageTool) Description() string {
	return "查询指定主机当前 CPU 使用率"
}

// Definition 返回工具定义，供 LLM Function Calling 使用
func (t *CPUUsageTool) Definition() llm.ToolDefinition {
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

// CPUUsageArgs 定义工具执行参数
type CPUUsageArgs struct {
	Hostname string `json:"hostname"`
}

// CPUUsageResult 定义工具执行结果
type CPUUsageResult struct {
	Hostname string  `json:"hostname"`
	Usage    float64 `json:"cpu_usage"`
	Unit     string  `json:"unit"`
}

// Execute 执行 CPU 使用率查询
func (t *CPUUsageTool) Execute(
	ctx context.Context,
	arguments json.RawMessage,
) (string, error) {
	// 1. 检查上下文是否已取消
	if err := ctx.Err(); err != nil {
		return "", err
	}

	// 2. 解析参数
	var args CPUUsageArgs

	if err := json.Unmarshal(arguments, &args); err != nil {
		return "", fmt.Errorf("invalid arguments: %w", err)
	}

	// 3. 校验参数
	if args.Hostname == "" {
		return "", errors.New("hostname cannot be empty")
	}

	// 4. 模拟查询 CPU 使用率
	result := CPUUsageResult{
		Hostname: args.Hostname,
		Usage:    78.5,
		Unit:     "%",
	}

	// 5. 序列化执行结果
	output, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("marshal CPU usage result failed: %w", err)
	}

	return string(output), nil
}
