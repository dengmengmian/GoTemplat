package errs

// 本文件定义统一错误结构和常用错误构造函数。

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

// AppError 表示统一业务错误结构，便于跨层传递和输出。
type AppError struct {
	Code    Code           `json:"code"`
	Message string         `json:"message"`
	Status  int            `json:"-"`
	Details map[string]any `json:"details,omitempty"`
	Err     error          `json:"-"`
}

// Error 返回业务错误的字符串表示。
func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap 返回被包装的底层错误。
func (e *AppError) Unwrap() error {
	return e.Err
}

// New 创建统一业务错误对象。
func New(code Code, status int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Status:  status,
		Err:     err,
	}
}

// BadRequest 创建参数错误类型的业务错误。
func BadRequest(message string, err error) error {
	return New(CodeBadRequest, http.StatusBadRequest, message, err)
}

// BadRequestWithDetails 创建附带字段详情的参数错误。
func BadRequestWithDetails(message string, details map[string]any, err error) error {
	appErr := New(CodeBadRequest, http.StatusBadRequest, message, err)
	appErr.Details = details
	return appErr
}

// Unauthorized 创建未认证错误。
func Unauthorized(message string) error {
	return New(CodeUnauthorized, http.StatusUnauthorized, message, nil)
}

// Forbidden 创建无权限错误。
func Forbidden(message string) error {
	return New(CodeForbidden, http.StatusForbidden, message, nil)
}

// NotFound 创建资源不存在错误。
func NotFound(message string, err error) error {
	return New(CodeNotFound, http.StatusNotFound, message, err)
}

// Conflict 创建资源冲突错误。
func Conflict(message string, err error) error {
	return New(CodeConflict, http.StatusConflict, message, err)
}

// TooManyRequests 创建请求过于频繁错误。
func TooManyRequests(message string) error {
	return New(CodeRateLimited, http.StatusTooManyRequests, message, nil)
}

// ServiceUnavailable 创建服务不可用错误。
func ServiceUnavailable(message string, err error) error {
	return New(CodeUnavailable, http.StatusServiceUnavailable, message, err)
}

// Internal 创建内部错误。
func Internal(message string, err error) error {
	return New(CodeInternal, http.StatusInternalServerError, message, err)
}

// IsUniqueViolation 判断错误是否为数据库唯一约束冲突。
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// ConstraintName 提取数据库约束冲突对应的约束名。
func ConstraintName(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.ConstraintName
	}
	return ""
}

// As 将任意错误转换为统一业务错误结构。
func As(err error) *AppError {
	if err == nil {
		return nil
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return New(CodeNotFound, http.StatusNotFound, "resource not found", err)
	}
	return New(CodeInternal, http.StatusInternalServerError, "internal server error", err)
}
