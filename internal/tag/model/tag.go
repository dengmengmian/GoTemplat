// Package model defines database table mappings for tag entities.
package model

// 本文件定义标签表映射结构。

import "gotribe/internal/database"

// Tag 定义标签表的字段映射。
type Tag struct {
	database.BaseModel
	Title       string `gorm:"column:title"`
	Slug        string `gorm:"column:slug"`
	Description string `gorm:"column:description"`
	Color       string `gorm:"column:color"`
	Sort        int64  `gorm:"column:sort"`
	Count       int64  `gorm:"column:count"`
	Status      int16  `gorm:"column:status"`
}

// TableName 返回当前模型对应的数据表名。
func (Tag) TableName() string {
	return "tag"
}
