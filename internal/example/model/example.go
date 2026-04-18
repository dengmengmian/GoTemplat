// Package model defines database table mappings for example module entities.
package model

// 本文件定义 example 模块使用的数据表映射。

import "gotribe/internal/database"

// Example 表示示例业务单主表。
type Example struct {
	database.BaseModel
	ExampleID     string `gorm:"column:example_id"`
	ProjectID     string `gorm:"column:project_id"`
	UserID        int64  `gorm:"column:user_id"`
	OwnerUsername string `gorm:"column:owner_username"`
	OwnerNickname string `gorm:"column:owner_nickname"`
	Name          string `gorm:"column:name"`
	Description   string `gorm:"column:description"`
	Status        int16  `gorm:"column:status"`
	PrimaryPostID string `gorm:"column:primary_post_id"`
}

// TableName 返回示例业务单主表表名。
func (Example) TableName() string {
	return "example"
}

// ExamplePost 表示示例业务单与文章的关联表。
type ExamplePost struct {
	database.BaseModel
	ExampleRecordID int64  `gorm:"column:example_record_id"`
	ProjectID       string `gorm:"column:project_id"`
	UserID          int64  `gorm:"column:user_id"`
	PostID          string `gorm:"column:post_id"`
	PostTitle       string `gorm:"column:post_title"`
	PostType        int16  `gorm:"column:post_type"`
	PostStatus      int16  `gorm:"column:post_status"`
	Sort            int    `gorm:"column:sort"`
}

// TableName 返回示例业务单关联表表名。
func (ExamplePost) TableName() string {
	return "example_post"
}
