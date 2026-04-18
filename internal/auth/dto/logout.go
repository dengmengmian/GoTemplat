package dto

// 本文件定义登出接口使用的请求数据结构。

// LogoutRequest 表示退出登录接口的请求参数。
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
