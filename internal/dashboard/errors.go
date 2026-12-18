package dashboard

// Stable error codes returned by the dashboard API. User-facing
// messages stay free of paths and library errors; the technical cause
// is only written to the server log.
const (
	CodeNotFound        = "not_found"
	CodeReadOnly        = "read_only"
	CodeConflict        = "conflict"
	CodeInvalidRequest  = "invalid_request"
	CodeInternal        = "internal"
	CodeOriginForbidden = "origin_forbidden"
)

// Error is an API error that carries a code and a message safe to show
// in the dashboard. Cause is never serialized to the client.
type Error struct {
	Code    string
	Message string
	Status  int
	Cause   error
}

func (e *Error) Error() string { return "[" + e.Code + "] " + e.Message }

func (e *Error) Unwrap() error { return e.Cause }

func notFoundError() *Error {
	return &Error{
		Code:    CodeNotFound,
		Message: "未找到该技能，可能已被其他程序修改，请刷新后重试",
		Status:  404,
	}
}

func readOnlyError() *Error {
	return &Error{
		Code:    CodeReadOnly,
		Message: "该来源的技能为只读，无法启用或禁用",
		Status:  409,
	}
}

func conflictError() *Error {
	return &Error{
		Code:    CodeConflict,
		Message: "目标目录已存在同名技能，请先处理后再试",
		Status:  409,
	}
}

func invalidRequestError(message string) *Error {
	return &Error{Code: CodeInvalidRequest, Message: message, Status: 400}
}

func internalError(cause error) *Error {
	return &Error{
		Code:    CodeInternal,
		Message: "操作未完成，请查看服务日志后重试",
		Status:  500,
		Cause:   cause,
	}
}
