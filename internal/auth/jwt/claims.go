// Package jwt provides JWT token generation, parsing, and lifecycle management.
package jwt

// 本文件定义 JWT claims 结构。

import "github.com/golang-jwt/jwt/v5"

// Claims 描述访问令牌中保存的用户身份声明。
type Claims struct {
	UserID    int64  `json:"uid"`
	Username  string `json:"username"`
	ProjectID string `json:"project_id"`
	jwt.RegisteredClaims
}
