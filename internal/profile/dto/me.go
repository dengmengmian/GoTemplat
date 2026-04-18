package dto

// 本文件定义当前用户资料接口的响应结构。

// MeResponse 表示当前用户资料接口的响应数据。
type MeResponse struct {
	ID         int64  `json:"id"`
	Username   string `json:"username"`
	ProjectID  string `json:"project_id"`
	Nickname   string `json:"nickname"`
	Email      string `json:"email"`
	Phone      string `json:"phone"`
	Sex        string `json:"sex"`
	Status     int16  `json:"status"`
	Birthday   string `json:"birthday"`
	Background string `json:"background"`
	Ext        string `json:"ext"`
	AvatarURL  string `json:"avatar_url"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}
