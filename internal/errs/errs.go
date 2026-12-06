package errs

import "fmt"

const (
	CodeInvalidParam = 1001
	CodeNotFound     = 1002
	CodeInternal     = 1003
	CodeConflict     = 1004
	CodeForbidden    = 1005
	CodeFailed       = 1006
)

type Error struct {
	Code int
	Msg  string
}

func New(code int, msg string) *Error {
	return &Error{Code: code, Msg: msg}
}

func Newf(code int, format string, args ...any) *Error {
	return &Error{Code: code, Msg: fmt.Sprintf(format, args...)}
}

func (e *Error) Error() string {
	return e.Msg
}

func CodeOf(err error) int {
	if e, ok := err.(*Error); ok {
		return e.Code
	}
	return CodeInternal
}

func MessageOf(err error) string {
	if e, ok := err.(*Error); ok {
		return e.Msg
	}
	if err == nil {
		return ""
	}
	return err.Error()
}
