// Package dto defines request and response structures for the authentication module.
package dto

// 本文件定义登录接口使用的请求与响应数据结构。

// LoginRequest 表示登录接口的请求参数。
type LoginRequest struct {
	Identity string `json:"identity" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UserSummary 表示登录响应中返回的用户摘要信息。
type UserSummary struct {
	ID        int64  `json:"id"`
	Username  string `json:"username"`
	Nickname  string `json:"nickname"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	AvatarURL string `json:"avatar_url"`
	ProjectID string `json:"project_id"`
}

// AuthResponse 表示登录或刷新令牌接口的响应数据。
type AuthResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	TokenType    string      `json:"token_type"`
	ExpiresIn    int64       `json:"expires_in"`
	User         UserSummary `json:"user"`
}
