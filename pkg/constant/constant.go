// Package constant 定义全局应用常量。
package constant

// 上下文键
const (
	// ContextKeyUserID 是 context 中用户 ID 的键。
	ContextKeyUserID = "user_id"
	// ContextKeyUsername 是 context 中用户名的键。
	ContextKeyUsername = "username"
	// ContextKeyEmail 是 context 中邮箱的键。
	ContextKeyEmail = "email"
	// ContextKeyRequestID 是 context 中请求 ID 的键。
	ContextKeyRequestID = "request_id"
	// ContextKeyTraceID 是 context 中追踪 ID 的键。
	ContextKeyTraceID = "trace_id"
	// ContextKeyRole 是 context 中用户角色的键。
	ContextKeyRole = "role"
)

// 状态值
const (
	// StatusActive 表示激活状态。
	StatusActive = 1
	// StatusInactive 表示未激活状态。
	StatusInactive = 0
	// StatusDeleted 表示已删除状态。
	StatusDeleted = -1
	// StatusPending 表示待处理状态。
	StatusPending = 2
	// StatusDisabled 表示已禁用状态。
	StatusDisabled = 3
)
