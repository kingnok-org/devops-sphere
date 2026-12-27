// Package errs 提供业务错误类型，Service 层返回该类型，Handler 层统一转换为 HTTP 响应。
package errs

// AppError 业务错误，Code 同时作为 HTTP 状态码使用
type AppError struct {
	Code int
	Msg  string
	Err  error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Msg + ": " + e.Err.Error()
	}
	return e.Msg
}

func (e *AppError) Unwrap() error { return e.Err }

// New 创建业务错误
func New(code int, msg string) *AppError {
	return &AppError{Code: code, Msg: msg}
}

// Wrap 包装底层错误，保留内部错误信息（不返回给客户端）
func Wrap(code int, msg string, err error) *AppError {
	return &AppError{Code: code, Msg: msg, Err: err}
}

// BadRequest 参数错误
func BadRequest(msg string) *AppError { return New(400, msg) }

// Unauthorized 未认证
func Unauthorized(msg string) *AppError { return New(401, msg) }

// Forbidden 无权限
func Forbidden(msg string) *AppError { return New(403, msg) }

// NotFound 资源不存在
func NotFound(msg string) *AppError { return New(404, msg) }

// Conflict 资源冲突
func Conflict(msg string) *AppError { return New(409, msg) }

// Internal 服务内部错误
func Internal(msg string, err error) *AppError { return Wrap(500, msg, err) }
