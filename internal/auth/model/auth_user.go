// Package model defines database table mappings for authentication-related entities.
package model

// 本文件定义认证场景下使用的用户表映射。

import (
	"gotribe/internal/database"
	usermodel "gotribe/internal/usermodel"
)

// User 定义认证场景下用户表的字段映射。
type User struct {
	database.BaseModel
	usermodel.Core
}

// TableName 返回当前模型对应的数据表名。
func (User) TableName() string {
	return "user"
}
