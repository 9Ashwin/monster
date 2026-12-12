package errno

import (
	"errors"
	"fmt"
)

// Errno is the error type used across monster.
type Errno struct {
	HTTP    int
	Code    string
	Message string
}

// Error implements the error interface.
func (err *Errno) Error() string {
	return err.Message
}

// SetMessage overwrites the Message field.
//
// It mutates the receiver; use WithMessage for the shared error values so a
// request-specific message never leaks into other requests.
func (err *Errno) SetMessage(format string, args ...any) *Errno {
	err.Message = fmt.Sprintf(format, args...)
	return err
}

// WithMessage returns a copy of err carrying a formatted message. The shared
// *Errno values are package-level singletons, so mutating them is racy.
func (err *Errno) WithMessage(format string, args ...any) *Errno {
	clone := *err
	return clone.SetMessage(format, args...)
}

// Decode extracts an HTTP status, business code and message from err.
func Decode(err error) (int, string, string) {
	if err == nil {
		return OK.HTTP, OK.Code, OK.Message
	}

	if typed, ok := errors.AsType[*Errno](err); ok {
		return typed.HTTP, typed.Code, typed.Message
	}

	// Unknown errors surface as an internal server error.
	return InternalServerError.HTTP, InternalServerError.Code, err.Error()
}
