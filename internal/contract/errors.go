package contract

import "errors"

type ErrorCode string

const (
	ErrInvalidArgument  ErrorCode = "invalid_argument"
	ErrNotFound         ErrorCode = "not_found"
	ErrPermissionDenied ErrorCode = "permission_denied"
)

type Error struct {
	Code    ErrorCode
	Message string
}

func (e *Error) Error() string {
	return string(e.Code) + ": " + e.Message
}

func InvalidArgument(msg string) error {
	return &Error{Code: ErrInvalidArgument, Message: msg}
}

func NotFound(msg string) error {
	return &Error{Code: ErrNotFound, Message: msg}
}

func PermissionDenied(msg string) error {
	return &Error{Code: ErrPermissionDenied, Message: msg}
}

func IsPermissionDenied(err error) bool {
	var contractErr *Error
	return errors.As(err, &contractErr) && contractErr.Code == ErrPermissionDenied
}
