package dto

// 本文件定义跨模块传递用户快照时使用的数据结构。

// UserSnapshot 表示供其他模块复用的用户快照信息。
type UserSnapshot struct {
	UserID    int64  `json:"user_id"`
	Username  string `json:"username"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatar_url"`
}
