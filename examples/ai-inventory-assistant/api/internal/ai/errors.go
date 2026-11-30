package ai

import "net/http"

const (
	CodeProviderTimeout = "AI_PROVIDER_TIMEOUT"
	CodeProviderError   = "AI_PROVIDER_ERROR"
)

// Error is a provider failure. Shop returns Status, Code, Message, and Details.
type Error struct {
	Status  int
	Code    string
	Message string
	Details []string
	retry   bool
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	return e.Message
}

func errProvider(retry bool) *Error {
	return &Error{
		Status:  http.StatusBadGateway,
		Code:    CodeProviderError,
		Message: "OpenRouter failed",
		Details: []string{},
		retry:   retry,
	}
}

func errTimeout() *Error {
	return &Error{
		Status:  http.StatusServiceUnavailable,
		Code:    CodeProviderTimeout,
		Message: "OpenRouter did not answer within 15 seconds",
		Details: []string{},
		retry:   true,
	}
}
