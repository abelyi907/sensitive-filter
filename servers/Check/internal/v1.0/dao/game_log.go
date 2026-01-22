/**
 * @Author: wyj
 * @Date: 2024/1/2 17:14
 * @Description:
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package dao

import "Server/framework/db"

type ReqLogList struct {
	MerchantIds  string `json:"merchant_ids" form:"merchant_ids"`
	UserId       int    `json:"user_id" form:"user_id"`
	MerchantType int    `json:"merchant_type" form:"merchant_type"`
	GameIDS      string `json:"game_ids" form:"game_ids"`
	EditionIDs   string `json:"edition_ids" form:"edition_ids"`
	db.ReqList
}

type ReqItemsSource struct {
	ItemType int    `json:"item_type" form:"item_type"` // --0:装备   1:道具
	GameId   int    `json:"game_ids" form:"game_ids"`
	ItemGuid string `json:"item_guid" form:"item_guid" validate:"required" msg:"物品的guid号不能为空"` // 物品的guid号
	UserId   int    `json:"user_id" form:"user_id"`                                                    // 用户id
}

type ReqLogChat struct {
	GameId     uint   `json:"game_id" form:"game_id"`
	ChatType   int    `json:"chat_type" form:"chat_type"`
	BeginDate  string `json:"begin_date" form:"begin_date"`
	EndDate    string `json:"end_date" form:"end_date"`
	PlayerName string `json:"player_name" form:"player_name"`
	Remark     string `json:"remark" form:"remark"`
	UserId     uint   `json:"user_id" form:"user_id"`
	db.ReqList
}
type ReqOtherMoneyRank struct {
	GameId    uint   `json:"game_id" form:"game_id" validate:"required" msg:"GameId不正确"`
	UserId    uint   `json:"user_id" form:"user_id"`
	StartTime string `json:"start_time" form:"start_time" validate:"required" msg:"开始时间不能为空" `
	EndTime   string `json:"end_time" form:"end_time" validate:"required" msg:"结束时间不正确"`
}
