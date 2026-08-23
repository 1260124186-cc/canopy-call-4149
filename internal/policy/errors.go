package policy

import (
	"context"
	"errors"
)

type Code string

const (
	CodeInvalidInput Code = "invalid_input"
	CodeMissing      Code = "missing"
	CodeConflict     Code = "conflict"
	CodeInternal     Code = "internal"
)

type CodedError struct {
	Code    Code
	Message string
	Cause   error
}

func (e CodedError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return string(e.Code)
}
func (e CodedError) Unwrap() error { return e.Cause }
func ClassifyError(err error) Code {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return CodeInternal
	}
	return CodeInvalidInput
}
func IsClientError(code Code) bool {
	return code == CodeInvalidInput || code == CodeMissing || code == CodeConflict
}
func PolicyErrorMessage(code Code) string {
	messages := map[Code]string{
		CodeInvalidInput: "input is invalid",
		CodeMissing:      "record is missing",
		CodeConflict:     "state conflict",
		CodeInternal:     "internal failure",
	}
	if message, ok := messages[code]; ok {
		return message
	}
	return "unknown policy error"
}
