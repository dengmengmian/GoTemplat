// Package model defines database table mappings for user event entities.
package model

// 本文件定义用户行为表映射结构。

import "gotribe/internal/database"

// UserEvent 定义用户行为事件表的字段映射。
type UserEvent struct {
	database.BaseModel
	UserID      int64  `gorm:"column:user_id"`
	ProjectID   string `gorm:"column:project_id"`
	EventType   int16  `gorm:"column:event_type"`
	EventDetail string `gorm:"column:event_detail"`
	Duration    int    `gorm:"column:duration"`
	IP          string `gorm:"column:ip"`
	UserAgent   string `gorm:"column:user_agent"`
	Referer     string `gorm:"column:referer"`
	Platform    string `gorm:"column:platform"`
}

// TableName 返回当前模型对应的数据表名。
func (UserEvent) TableName() string {
	return "user_event"
}
