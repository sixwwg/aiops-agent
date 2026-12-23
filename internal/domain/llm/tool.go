package llm

import "encoding/json"

type ToolDefinition struct {
	Type     string
	Function FunctionDefinition
}

type FunctionDefinition struct {
	Name        string
	Description string
	Parameters  json.RawMessage
}

func NewToolDefinition(
	name string,
	description string,
	parameters json.RawMessage,
) ToolDefinition {
	return ToolDefinition{
		Type: "function",
		Function: FunctionDefinition{
			Name:        name,
			Description: description,
			Parameters:  parameters,
		},
	}
}
