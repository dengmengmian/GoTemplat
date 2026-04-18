// Package dto defines request and response structures for the profile module.
package dto

// 本文件定义修改密码接口的请求结构。

// ChangePasswordRequest 表示修改当前用户密码接口的请求参数。
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
}
