// Package model defines database table mappings for post entities.
package model

// 本文件定义帖子表映射结构。

import (
	"time"

	"gotribe/internal/database"
)

// Post 定义文章表的字段映射。
type Post struct {
	database.BaseModel
	PostID       string     `gorm:"column:post_id"`
	CategoryID   int64      `gorm:"column:category_id"`
	ProjectID    string     `gorm:"column:project_id"`
	UserID       int64      `gorm:"column:user_id"`
	Author       string     `gorm:"column:author"`
	Title        string     `gorm:"column:title"`
	Content      string     `gorm:"column:content"`
	HTMLContent  string     `gorm:"column:html_content"`
	Description  string     `gorm:"column:description"`
	Ext          string     `gorm:"column:ext"`
	Icon         string     `gorm:"column:icon"`
	View         int64      `gorm:"column:view"`
	Type         int16      `gorm:"column:type"`
	IsTop        int16      `gorm:"column:is_top"`
	IsPasswd     int16      `gorm:"column:is_passwd"`
	Password     string     `gorm:"column:pass_word"`
	Status       int16      `gorm:"column:status"`
	UnitPrice    int        `gorm:"column:unit_price"`
	Location     string     `gorm:"column:location"`
	People       string     `gorm:"column:people"`
	Time         *time.Time `gorm:"column:time"`
	Images       string     `gorm:"column:images"`
	ShowTime     *time.Time `gorm:"column:show_time"`
	Video        string     `gorm:"column:video"`
	DynamicType  string     `gorm:"column:dynamic_type"`
	Sort         int64      `gorm:"column:sort"`
	EventStartAt *time.Time `gorm:"column:event_start_at"`
	EventEndAt   *time.Time `gorm:"column:event_end_at"`
	RegisterURL  string     `gorm:"column:register_url"`
}

// TableName 返回当前模型对应的数据表名。
func (Post) TableName() string {
	return "post"
}
