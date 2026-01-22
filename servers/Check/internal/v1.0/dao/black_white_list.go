package dao

import "Server/framework/db"

type BlackWhiteListCreateReq struct {
	ListType uint   `json:"list_type" binding:"required" name:"黑白名单类型:1:白名单;2:黑名单"`
	ValType  uint   `json:"val_type" binding:"required" name:"值类型:1:账号;2:IP;3:机器码"`
	Val      string `json:"val" binding:"required" name:"对应类型值"`
	// Extend     string `json:"extend"  name:"扩展账号类型对应平台"`
	ExpireTime string `json:"expire_time" binding:"required" name:"过期时间:特殊处理永久为“0”"`
	MerchantId uint   `json:"merchant_id"   name:"商户ID"`
	UserId     uint   `json:"user_id"   name:"用户ID"`
	Remark     string `json:"remark"  name:"备注"`
	GameId     uint   `json:"game_id" name:"游戏ID"`
	EditionId  uint   `json:"edition_id" name:"版本ID"`
}

type BlackWhiteListUpdateReq struct {
	Id uint `json:"id" binding:"required" name:"数据ID"`
	BlackWhiteListCreateReq
}

type BlackWhiteListDelReq struct {
	Ids []uint `json:"ids" binding:"required" name:"数据ID"`
}

type BlackWhiteListReq struct {
	List     db.ReqList
	ListType uint `form:"list_type" name:"黑白名单类型:1:白名单;2:黑名单"`
	ValType  uint `form:"val_type" name:"值类型:1:账号;2:IP;3:机器码"`
}

type BlackWhiteListPostponeReq struct {
	Id uint `json:"id" name:"数据ID"`
}
