package contract

import "fmt"

type Info struct {
	Started     bool   `json:"started"`
	CoreVersion string `json:"core_version"`
	NodeVersion string `json:"node_version"`
	ExecutionID string `json:"execution_id,omitempty"`
}

type Error struct {
	Status int
	Code   string
	cause  error
}

func (e *Error) Error() string {
	return fmt.Sprintf("Xray Node returned %s (HTTP %d)", e.Code, e.Status)
}

func RemoteError(status int, reason string, cause error) *Error {
	return &Error{Status: status, Code: reason, cause: cause}
}

func (e *Error) Unwrap() error { return e.cause }
