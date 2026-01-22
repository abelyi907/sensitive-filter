package dao

import "Server/framework/db"

type ReqUserUpdateMain struct {
	Password    string `json:"password"`
	Mobile      string `json:"mobile"`
	ParentId    uint   `json:"parent_id"`
	EcsId       uint   `json:"ecs_id" form:"ecs_id"`
	TagEcsGroup string `json:"tag_ecs_group"`
	Enable      uint   `json:"enable"`
	// MerchantID uint   `json:"merchant_id"`
}
type ReqUserUpdateProtected struct {
	Id uint `json:"id"   form:"id"`
	ReqUserUpdateMain
	Roles    []uint `json:"roles" form:"roles"`
	Editions []uint `json:"editions" form:"editions"`
}
type ReqUserUpdatePrivate struct {
	db.ReqId
	ReqUserUpdateMain
	Roles    []uint `json:"roles" form:"roles"`
	Editions []uint `json:"editions" form:"editions"` // 当是子账号时，允话查看的版本
}

// 修改密码
type ReqUpdatePassword struct {
	OldPassword   string `json:"old_password"`
	NewPassword   string `json:"new_password"`
	ReNewPassword string `json:"re_new_password" validate:"eqfield=NewPassword" msg:"两次密码不一致"`
}

type ReqRoles struct {
	Name   string `json:"name" form:"name"`
	UserId uint   `json:"user_id"`
}

type ReqLoginLogs struct {
	UserId uint `json:"user_id"`
	List   db.ReqList
}

type ReqPermission struct {
	Name string `json:"name" form:"name"`
}

type ReqUserAudit struct {
	Id     uint `json:"id"   form:"id" validate:"required" msg:"ID不能为空"`
	Enable uint `json:"enable" form:"id"`
}
