package ai

import (
	"context"
	"log/slog"

	"ai-inventory-assistant/api/internal/config"
	"ai-inventory-assistant/api/internal/logging"
)

// ToolChoice is the predefined stock tool the model chose.
// An empty Name means no tool.
type ToolChoice struct {
	Name        string
	ProductName string
}

// ChooseTool asks OpenRouter which predefined stock tool matches question.
// Shop calls this, then runs that tool's checked-in query. This does not run SQL.
func ChooseTool(ctx context.Context, question string) (ToolChoice, error) {
	cfg, err := config.Load()
	if err != nil {
		return ToolChoice{}, errProvider(false)
	}
	return newClient(cfg, logging.New()).choose(ctx, question)
}

func newClient(cfg config.Config, log *slog.Logger) *client {
	c := &client{
		cfg:     cfg,
		http:    newHTTPClient(),
		timeout: attemptTimeout,
	}
	if log != nil {
		c.log = log
	}
	return c
}
