package dto

// 本文件定义刷新 token 接口使用的请求数据结构。

// RefreshRequest 表示刷新令牌接口的请求参数。
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}
