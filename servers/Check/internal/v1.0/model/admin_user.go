package model

import (
	"Server/framework/db"
	"sync"
)

type AdminUser struct {
	Id      uint   `gorm:"column:id;type:uint;primary_key;AUTO_INCREMENT" json:"id"`
	Account string `gorm:"column:account;type:varchar(100);comment:账号" json:"account" search:"true"`
	db.CUD
}

func (AdminUser) TableName() string {
	return "admin_users"
}

var (
	adminUserOnce      sync.Once
	adminUserSearchSet []string
)

func (AdminUser) SearchSet() []string {
	adminUserOnce.Do(func() {
		adminUserSearchSet = db.BuildSearchSet(AdminUser{})
	})
	return adminUserSearchSet
}
