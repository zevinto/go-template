package errorsx

import (
	"fmt"
)

type AppError struct {
	Code    int
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("code: %d, msg: %s, original_err: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("code: %d, msg: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code int, msg string) *AppError {
	return &AppError{
		Code:    code,
		Message: msg,
	}
}

func Wrap(err error, code int, msg string) *AppError {
	return &AppError{
		Code:    code,
		Message: msg,
		Err:     err,
	}
}
