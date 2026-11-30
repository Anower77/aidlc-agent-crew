package httpx

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v5"
)

const (
	codeValidation = "VALIDATION_ERROR"
	codeNotFound   = "NOT_FOUND"
	codeInternal   = "INTERNAL_ERROR"
	codeMethod     = "METHOD_NOT_ALLOWED"
)

type errorBody struct {
	Error errorDetail `json:"error"`
}

type errorDetail struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Details []string `json:"details"`
}

type statusError struct {
	status  int
	code    string
	message string
	details []string
}

func (e *statusError) Error() string {
	return e.message
}

func (e *statusError) StatusCode() int {
	return e.status
}

func HandleError(log *slog.Logger) echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {
		if r, _ := echo.UnwrapResponse(c.Response()); r != nil && r.Committed {
			return
		}

		var se *statusError
		if errors.As(err, &se) {
			if se.status >= http.StatusInternalServerError {
				logRequestError(log, c, se.status, err)
			}
			_ = writeError(c, se.status, se.code, se.message, se.details)
			return
		}

		status := echo.StatusCode(err)
		if status == 0 || status >= http.StatusInternalServerError {
			logRequestError(log, c, http.StatusInternalServerError, err)
			_ = writeError(c, http.StatusInternalServerError, codeInternal, "internal error", nil)
			return
		}

		code, message := clientError(status)
		_ = writeError(c, status, code, message, nil)
	}
}

func clientError(status int) (string, string) {
	switch status {
	case http.StatusNotFound:
		return codeNotFound, "not found"
	case http.StatusMethodNotAllowed:
		return codeMethod, "method not allowed"
	default:
		return codeValidation, "request breaks the contract"
	}
}

func writeError(c *echo.Context, status int, code, message string, details []string) error {
	if details == nil {
		details = []string{}
	}
	return c.JSON(status, errorBody{Error: errorDetail{
		Code:    code,
		Message: message,
		Details: details,
	}})
}

func logRequestError(log *slog.Logger, c *echo.Context, status int, err error) {
	req := c.Request()
	requestID, _ := c.Get("request_id").(string)
	log.Error("request failed",
		"request_id", requestID,
		"method", req.Method,
		"path", req.URL.Path,
		"status", status,
		"error", err.Error(),
	)
}
