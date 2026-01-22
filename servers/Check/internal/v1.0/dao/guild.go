/**
 * @Author: wyj
 * @Date: 2023/12/11 16:25
 * @Description:
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package dao

import "Server/framework/db"

type ReqGuildList struct {
	MerchantIds  string `json:"merchant_ids" form:"merchant_ids"`
	MerchantType int    `json:"merchant_type" form:"merchant_type"`
	GameIDS      string `json:"game_ids" form:"game_ids"`
	EditionIDs   string `json:"edition_ids" form:"edition_ids"`
	UserId       int    `json:"user_id" form:"user_id"`
	GcDeleted    int    `json:"gc_deleted" form:"gc_deleted"`
	db.ReqList
}
