package dao

type ReqQuickEntranceUpdate struct {
	MenuId []uint `json:"menu_id" binding:"required" form:"menu_id"` //快捷入口菜单栏目ID
	UserId uint   `json:"user_id"`
}

type ReqQuickEntrances struct {
	UserId uint `json:"user_id"`
}
