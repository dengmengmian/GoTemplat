package dto

// 本文件定义更新个人资料接口的请求结构。

// UpdateProfileRequest 表示更新当前用户资料接口的请求参数。
type UpdateProfileRequest struct {
	Nickname   *string `json:"nickname"`
	Email      *string `json:"email"`
	Phone      *string `json:"phone"`
	Sex        *string `json:"sex"`
	Birthday   *string `json:"birthday"`
	Background *string `json:"background"`
	Ext        *string `json:"ext"`
	AvatarURL  *string `json:"avatar_url"`
}
