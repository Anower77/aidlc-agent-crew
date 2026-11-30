package shop

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"ai-inventory-assistant/api/internal/ai"
)

const (
	ToolOnHand     = "goods_on_hand"
	ToolReceived   = "goods_received"
	ToolSold       = "goods_sold"
	ToolOutOfStock = "out_of_stock"
	ToolRunningLow = "running_low"
	ToolRunOut     = "run_out_in_three_days"
	ToolTopSellers = "top_sellers"
	ToolUnitsLeft  = "units_left"
	ToolReorder    = "reorder"
	ToolFollowUp   = "follow_up"
)

// ToolCall is the predefined tool the model chose.
// ProductName is set only for units_left.
type ToolCall struct {
	Name        string
	ProductName string
}

// Chooser returns the tool to run. It does not receive shop rows.
type Chooser func(ctx context.Context, question string) (ToolCall, error)

// CallError is a provider failure safe to show to the client.
type CallError struct {
	Status  int
	Code    string
	Message string
	Details []string
}

func (e *CallError) Error() string {
	if e == nil || e.Message == "" {
		return "the model provider failed"
	}
	return e.Message
}

// ModelChooser is the only shop call into api/internal/ai.
// It asks which predefined tool the model chose. It does not send rows or open its own provider client.
func ModelChooser(ctx context.Context, question string) (ToolCall, error) {
	choice, err := ai.ChooseTool(ctx, strings.TrimSpace(question))
	if err != nil {
		return ToolCall{}, providerCallError(err)
	}
	return ToolCall{Name: strings.TrimSpace(choice.Name), ProductName: strings.TrimSpace(choice.ProductName)}, nil
}

func providerCallError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return err
	}
	var provider *ai.Error
	if errors.As(err, &provider) {
		details := provider.Details
		if details == nil {
			details = []string{}
		}
		return &CallError{Status: provider.Status, Code: provider.Code, Message: provider.Message, Details: details}
	}
	if errors.Is(err, context.DeadlineExceeded) || isTimeout(err) {
		return &CallError{Status: http.StatusServiceUnavailable, Code: "AI_PROVIDER_TIMEOUT", Message: "the model provider timed out"}
	}
	return &CallError{Status: http.StatusBadGateway, Code: "AI_PROVIDER_ERROR", Message: "the model provider failed"}
}

func isTimeout(err error) bool {
	var netErr interface{ Timeout() bool }
	return errors.As(err, &netErr) && netErr.Timeout()
}
