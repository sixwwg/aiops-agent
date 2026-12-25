package deepseek

import (
	"aiops-agent/internal/domain/llm"
	"aiops-agent/pkg/parse"
	"encoding/json"
	"errors"
)

func toDeepseekChatResponse(resp ChatResponse) (*llm.ChatResponse, error) {
	var choice Choice
	if len(resp.Choices) == 0 {
		return nil, errors.New("deepseek response contains no choices")
	}
	choice = resp.Choices[0]

	res := &llm.ChatResponse{
		ID:           resp.ID,
		Provider:     "deepseek",
		CreatedAt:    parse.ParseTimestampToTime(resp.Created),
		Model:        resp.Model,
		FinishReason: choice.FinishReason,
		Message: llm.Message{
			Role:      choice.Message.Role,
			Content:   choice.Message.Content,
			ToolCalls: toLLMToolCalls(choice.Message.ToolCalls),
		},
		Usage: llm.TokenUsage{
			PromptTokens:     resp.Usage.PromptTokens,
			CompletionTokens: resp.Usage.CompletionTokens,
			TotalTokens:      resp.Usage.TotalTokens,
		},
	}

	return res, nil
}

func toDeepseekChatRequest(req *llm.ChatRequest) (*ChatRequest, error) {
	if req == nil {
		return nil, errors.New("chat request cannot be nil")
	}

	messages := make([]Message, len(req.Messages))

	for i, m := range req.Messages {
		messages[i] = toDeepseekMessage(m)
	}

	res := &ChatRequest{
		Model:    req.Model,
		Messages: messages,
		Stream:   false,
		Tools:    toDeepseekTools(req.Tools),
	}

	return res, nil
}

func toDeepseekToolDefinition(tool llm.ToolDefinition) ToolDefinition {
	return ToolDefinition{
		Type: tool.Type,
		Function: FunctionDefinition{
			Name:        tool.Function.Name,
			Description: tool.Function.Description,
			Parameters:  tool.Function.Parameters,
		},
	}
}

func toDeepseekTools(tools []llm.ToolDefinition) []ToolDefinition {
	if len(tools) == 0 {
		return nil
	}

	result := make([]ToolDefinition, len(tools))

	for i, tool := range tools {
		result[i] = toDeepseekToolDefinition(tool)
	}

	return result
}

func toDeepseekMessage(message llm.Message) Message {
	return Message{
		Role:       message.Role,
		Content:    message.Content,
		ToolCalls:  toDeepseekToolCall(message.ToolCalls),
		ToolCallID: message.ToolCallID,
		Name:       message.Name,
	}
}

func toDeepseekToolCall(tcs []llm.ToolCall) []ToolCall {
	if len(tcs) == 0 {
		return nil
	}

	result := make([]ToolCall, len(tcs))

	for i, tc := range tcs {
		result[i] = ToolCall{
			ID:       tc.ID,
			Type:     tc.Type,
			Function: toDeepseekFunctionCall(tc.Function),
		}
	}

	return result
}

func toDeepseekFunctionCall(fc llm.FunctionCall) FunctionCall {
	return FunctionCall{
		Name:      fc.Name,
		Arguments: string(fc.Arguments),
	}
}

func toLLMToolCalls(tcs []ToolCall) []llm.ToolCall {
	if len(tcs) == 0 {
		return nil
	}

	result := make([]llm.ToolCall, len(tcs))
	for i, tc := range tcs {
		result[i] = llm.ToolCall{
			ID:       tc.ID,
			Type:     tc.Type,
			Function: toLLMFunctionCall(tc.Function),
		}
	}

	return result
}

func toLLMFunctionCall(fc FunctionCall) llm.FunctionCall {
	return llm.FunctionCall{
		Name:      fc.Name,
		Arguments: json.RawMessage(fc.Arguments),
	}
}
