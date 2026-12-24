package tool

import (
	"aiops-agent/internal/domain/llm"
	"errors"
	"fmt"
	"sync"
)

type Registry struct {
	mu      sync.RWMutex
	toolMap map[string]Tool
}

func NewRegistry() *Registry {
	return &Registry{
		toolMap: make(map[string]Tool),
	}
}

func (r *Registry) Register(t Tool) error {
	if t == nil {
		return errors.New("tool cannot be nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	name := t.Name()

	if _, ok := r.toolMap[name]; ok {
		return fmt.Errorf("tool %q already registered", name)
	}

	r.toolMap[name] = t
	return nil
}

func (r *Registry) Update(t Tool) error {
	if t == nil {
		return errors.New("tool cannot be nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	name := t.Name()

	if _, ok := r.toolMap[name]; !ok {
		return fmt.Errorf("tool %q not found", name)
	}

	r.toolMap[name] = t
	return nil
}

func (r *Registry) Get(name string) (Tool, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	t, ok := r.toolMap[name]
	return t, ok
}

func (r *Registry) List() []Tool {
	r.mu.RLock()
	defer r.mu.RUnlock()

	tools := make([]Tool, 0, len(r.toolMap))

	for _, t := range r.toolMap {
		tools = append(tools, t)
	}

	return tools
}

func (r *Registry) Definitions() []llm.ToolDefinition {
	r.mu.RLock()
	defer r.mu.RUnlock()

	definitions := make([]llm.ToolDefinition, 0, len(r.toolMap))

	for _, t := range r.toolMap {
		definitions = append(definitions, t.Definition())
	}

	return definitions
}
