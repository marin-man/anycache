package anycache

import "errors"

type Error struct {
	Code int
	Msg  string
}

func (e *Error) Error() string {
	return e.Msg
}

func (e *Error) Is(target error) bool {
	if target == nil {
		return false
	}
	if e == target {
		return true
	}

	var t *Error
	if errors.As(target, &t) {
		return e.Code == t.Code
	}
	return false
}

var ErrKeyNotFound = &Error{Code: 1001, Msg: "key not found"}
