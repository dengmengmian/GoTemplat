package usermodel

import "time"

// Core 定义 user 表在多个模块间共享的字段映射。
type Core struct {
	Username  string     `gorm:"column:username"`
	ProjectID string     `gorm:"column:project_id"`
	Password  string     `gorm:"column:password" json:"-"`
	Nickname  string     `gorm:"column:nickname"`
	Email     string     `gorm:"column:email"`
	Phone     string     `gorm:"column:phone"`
	Sex       string     `gorm:"column:sex"`
	Status    int16      `gorm:"column:status"`
	Birthday  *time.Time `gorm:"column:birthday"`
	AvatarURL string     `gorm:"column:avatar_url"`
}
