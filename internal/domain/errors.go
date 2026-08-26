package domain

import "fmt"

// ValidationError 表示请求输入校验失败，可携带字段级错误供前端定位。
type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

// NewValidationError 构造字段级校验错误。
func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{Field: field, Message: message}
}

// ConflictError 表示违反唯一性约束、终态约束或不变量。
type ConflictError struct {
	Resource string
	ID       string
	Message  string
}

func (e *ConflictError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.ID == "" {
		return fmt.Sprintf("%s 已存在或处于冲突状态", e.Resource)
	}
	return fmt.Sprintf("%s %q 已存在或处于冲突状态", e.Resource, e.ID)
}

// NotFoundError 表示目标实体不存在。
type NotFoundError struct {
	Resource string
	ID       string
}

func (e *NotFoundError) Error() string {
	if e.ID == "" {
		return fmt.Sprintf("%s 不存在", e.Resource)
	}
	return fmt.Sprintf("%s %q 不存在", e.Resource, e.ID)
}

// InvalidTransitionError 表示非法状态迁移。
type InvalidTransitionError struct {
	Entity string
	From   string
	To     string
}

func (e *InvalidTransitionError) Error() string {
	return fmt.Sprintf("%s 不允许从 %q 迁移到 %q", e.Entity, e.From, e.To)
}
