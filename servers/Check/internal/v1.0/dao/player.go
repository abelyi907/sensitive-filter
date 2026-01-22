/**
 * @Author: wyj
 * @Date: 2023/12/11 16:25
 * @Description:
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package dao

import "Server/framework/db"

type ReqPlayerList struct {
	MerchantIds     string `json:"merchant_ids" form:"merchant_ids"`
	MerchantType    int    `json:"merchant_type" form:"merchant_type"`
	GameIDS         string `json:"game_ids" form:"game_ids"`
	EditionIDs      string `json:"edition_ids" form:"edition_ids"`
	UserId          int    `json:"user_id" form:"user_id"`
	GCDeleted       int    `json:"gc_deleted" form:"gc_deleted"`
	AccountPlatform string `json:"account_platform" form:"account_platform"`
	db.ReqList
}
type ReqPlayerDetail struct {
	GameID     int    `json:"game_id" form:"game_id"`
	PlayerGUID string `json:"player_guid" form:"player_guid"`
	MerchantId string `json:"merchant_id" form:"merchant_id"`
}

type ReqRolesForPlayer struct {
	GameID  int    `json:"game_id" form:"game_id"`
	Account string `json:"account" form:"account" validate:"required" msg:"账号不能为空" `
	UserId  uint   `json:"user_id" `
	// AccountPlatform string `json:"account_platform" form:"account_platform"`
}

type ReqRolesExport struct {
	GameId   uint   `json:"game_id" form:"game_id"`
	RoleName string `json:"role_name" form:"role_name"`
}

// 角色交易
type ReqRolesTransaction struct {
	GameID                uint   `json:"game_id" form:"game_id"`
	SellerAccount         string `json:"seller_account" form:"seller_account" validate:"required" msg:"卖家账号不能为空" `
	SellerPlayerGuid      string `json:"seller_player_guid" form:"seller_player_guid" validate:"required" msg:"卖家角色不能为空" `
	SellerPhone           string `json:"seller_phone" form:"seller_phone" validate:"required" msg:"卖家手机号不能为空" `
	SellerPhoneCode       string `json:"seller_phone_code" form:"seller_phone_code"  `
	SellerAccountPlatform string `json:"seller_account_platform" form:"seller_account_platform"` // 卖家账号平台

	BuyerAccount         string `json:"buyer_account" form:"buyer_account" validate:"required" msg:"买家账号不能为空" `
	BuyerPhone           string `json:"buyer_phone" form:"buyer_phone" validate:"required" msg:"买家手机号不能为空" `
	BuyerPhoneCode       string `json:"buyer_phone_code" form:"buyer_phone_code"   `
	BuyerAccountPlatform string `json:"buyer_account_platform" form:"buyer_account_platform"` // 买家账号平台
	UserId               uint   `json:"user_id" `
}

type ReqRolesTransactionList struct {
	UserId uint `json:"user_id" form:"user_id"`
	List   db.ReqList
}

type RspRolesForPlayer struct {
	GameID     int    `json:"game_id"`
	GameName   string `json:"game_name"`
	PlayerGuid string `json:"player_guid"`
	PlayerName string `json:"player_name"`
	Phone      string `json:"phone"`
}

type ReqPayerLogin struct {
	Account  string `json:"account" validate:"required" msg:"账号不能为空" form:"account"`
	Password string `json:"password" validate:"min=3" msg:"密码不能为空" form:"password"`
}

type RspPlayerRoles struct {
	PlayerGuid string `json:"player_guid"`
	PlayerName string `json:"player_name"`
}
