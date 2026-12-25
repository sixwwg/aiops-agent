package agent

import (
	"aiops-agent/internal/domain/llm"
	"aiops-agent/internal/domain/tool"
	"context"
	"errors"
	"fmt"
)

const DefaultMaxIterations = 10

type AgentEngine struct {
	model         string
	llmClient     llm.LLMClient
	registry      *tool.Registry
	maxIterations int
}

func NewAgentEngine(
	llmClient llm.LLMClient,
	registry *tool.Registry,
	model string,
	maxIterations int,
) (*AgentEngine, error) {
	if llmClient == nil {
		return nil, errors.New("llm client cannot be nil")
	}

	if model == "" {
		return nil, errors.New("model cannot be empty")
	}

	if registry == nil {
		registry = tool.NewRegistry()
	}

	if maxIterations <= 0 {
		maxIterations = DefaultMaxIterations
	}

	return &AgentEngine{
		model:         model,
		llmClient:     llmClient,
		registry:      registry,
		maxIterations: maxIterations,
	}, nil
}

func (e *AgentEngine) Run(
	ctx context.Context,
	messages []llm.Message,
) ([]llm.Message, string, error) {

	for i := 0; i < e.maxIterations; i++ {

		// 1. 构造 LLM 请求
		chatReq := llm.ChatRequest{
			Model:    e.model,
			Messages: messages,
			Tools:    e.registry.Definitions(),
		}

		// 2. 调用 LLM
		response, err := e.llmClient.Chat(ctx, chatReq)
		if err != nil {
			return nil, "", fmt.Errorf("llm chat failed: %w", err)
		}

		// 3. 判断 LLM 返回结果
		switch response.FinishReason {

		case "stop":
			// 正常结束，追加 Assistant 消息
			messages = append(messages, response.Message)

			return messages, response.Message.Content, nil

		case "tool_calls":
			// 检查 Tool Calls 是否为空
			if len(response.Message.ToolCalls) == 0 {
				return nil, "", errors.New(
					"finish reason is tool_calls, but tool calls is empty",
				)
			}
			// 记录 Assistant 发起的工具调用
			messages = append(messages, response.Message)

			messages = append(messages, e.executeToolCalls(ctx, response.Message.ToolCalls)...)

		case "length":
			return nil, "", errors.New("llm response exceeds maximum length")

		default:
			return nil, "", fmt.Errorf(
				"unknown finish reason: %s",
				response.FinishReason,
			)
		}
	}

	return nil, "", errors.New("agent exceeds maximum iterations limit")
}

func (e *AgentEngine) executeToolCalls(
	ctx context.Context,
	toolCalls []llm.ToolCall,
) []llm.Message {
	res := make([]llm.Message, 0, len(toolCalls))

	for _, toolCall := range toolCalls {
		var result string

		fmt.Printf("Tool Name: %s\n", toolCall.Function.Name)
		fmt.Printf("Tool Arguments: %s\n", toolCall.Function.Arguments)

		tool, ok := e.registry.Get(toolCall.Function.Name)
		if !ok {
			result = fmt.Sprintf(
				"tool not found: %s",
				toolCall.Function.Name,
			)
		} else {
			output, err := tool.Execute(ctx, toolCall.Function.Arguments)
			if err != nil {
				result = fmt.Sprintf(
					"tool execution failed: %s",
					err.Error(),
				)
			} else {
				result = output
			}
		}

		res = append(res, llm.Message{
			Role:       "tool",
			ToolCallID: toolCall.ID,
			Content:    result,
		})
	}

	return res
}
