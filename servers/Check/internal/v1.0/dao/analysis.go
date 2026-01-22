/**
 * @Author: wyj
 * @Date: 2024/1/2 17:14
 * @Description:
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package dao

import "Server/framework/db"

type ReqAnalysis struct {
	ReqCommon
	ReqCommonTime
}
type ReqCommonTime struct {
	StartTime string `json:"start_time" form:"start_time"`
	EndTime   string `json:"end_time" form:"end_time"`
}
type ReqCommon struct {
	MerchantIds  string `json:"merchant_ids" form:"merchant_ids"`
	MerchantType int    `json:"merchant_type" form:"merchant_type"`
	GameIDS      string `json:"game_ids" form:"game_ids"`
	EditionIDs   string `json:"edition_ids" form:"edition_ids"`
	UserId       uint   `json:"user_id" form:"user_id"`
}
type ReqAnalysisLtv struct {
	ReqAnalysis
	MaxLTV int    `json:"max_ltv" form:"max_ltv"`
	LTVNum string `json:"ltv_num" form:"ltv_num"`
}

type ReqAnalysisStayRate struct {
	ReqAnalysis
	MaxStay int    `json:"max_stay" form:"max_stay"`
	StayNum string `json:"stay_num" form:"stay_num"`
}

type ReqAnalysisLossRate struct {
	ReqAnalysis
	MaxLevel int    `json:"max_level" form:"max_level"`
	Interval string `json:"interval" form:"interval"`
}
type ReqMoneyExpendCollect struct {
	Type             uint   `json:"type" form:"type"`             // --0:消耗  1:产出
	MoneyType        int    `json:"money_type" form:"money_type"` // 1:金币   2:元宝  3:金刚石  4:灵符
	GameId           uint   `json:"game_ids" form:"game_ids"`
	BeginDate        string `json:"begin_date" form:"begin_date"`               // 开始日期 2019-05-06
	EndDate          string `json:"end_date" form:"end_date"`                   // 结束日期 2019-05-06
	GuildConsumption uint   `json:"guild_consumption" form:"guild_consumption"` // 0：每日消耗  1：每日行会消耗
	GuildGuid        string `json:"guild_guid" form:"guild_guid"`               // 行会guid
	GcDeleted        uint   `json:"gc_deleted" form:"gc_deleted"`               // 0:正式  1：测试区删档角色(game center删除的玩家数据)
	UserId           uint   `json:"user_id" form:"user_id"`                     // 用户id
	Remark           string `json:"remark" form:"remark"`                       // 备注
	RegisterMerchId  string `json:"register_merch_id" form:"register_merch_id"`
	db.ReqList
}

type ReqMoneyExpendList struct {
	Type            int    `json:"type" form:"type"`             // --0:消耗  1:产出
	MoneyType       int    `json:"money_type" form:"money_type"` // 1:金币   2:元宝  3:金刚石  4:灵符
	GameId          uint   `json:"game_ids" form:"game_ids"`
	BeginDate       string `json:"begin_date" form:"begin_date"` // 开始日期 2019-05-06
	EndDate         string `json:"end_date" form:"end_date"`     // 结束日期 2019-05-06
	PlayerName      string `json:"player_name" form:"player_name"`
	GuildGuid       string `json:"guild_guid" form:"guild_guid"` // 行会名字
	GcDeleted       uint   `json:"gc_deleted" form:"gc_deleted"` // --0:正式  1：测试区删档角色(game center删除的玩家数据)
	UserId          uint   `json:"user_id" form:"user_id"`       // 用户id
	Remark          string `json:"remark" form:"remark"`
	RegisterMerchId string `json:"register_merch_id" form:"register_merch_id"`
	db.ReqList
}

type ReqAnalysisTOP struct {
	ReqCommon
	Period string `json:"period" form:"period"`
}

type ReqAnalysisDevices struct {
	EditionId string `json:"edition_id" form:"edition_id"`
	GameId    string `json:"game_id" form:"game_id"`
	UserId    uint   `json:"user_id" form:"user_id"`
}
type ReqAnalysisTopOnLines struct {
	EditionId string `json:"edition_id" form:"edition_id"`
	GameId    string `json:"game_id" form:"game_id"`
	UserId    uint   `json:"user_id" form:"user_id"`
}
type ReqRegUserList struct {
	Period    uint   `json:"period" form:"period"`         //0:今日  1：本周  2：本月
	EditionId string `json:"edition_id" form:"edition_id"` // 版本id，多个逗号分隔
	GameId    string `json:"game_id" form:"game_id"`
	UserId    uint   `json:"user_id" form:"user_id"`
	db.ReqList
}
type ReqTopActiveUserList struct {
	Period    uint   `json:"period" form:"period"`         //0:今日  1：本周  2：本月
	EditionId string `json:"edition_id" form:"edition_id"` // 版本id，多个逗号分隔
	GameId    string `json:"game_id" form:"game_id"`
	UserId    uint   `json:"user_id" form:"user_id"`
	db.ReqList
}

type ReqRank struct {
	ReqCommonTime
	RankType string `json:"rank_type" form:"rank_type"`
	UserId   uint   `json:"user_id" form:"user_id"`
}
type ReqPayRank struct {
	ReqRank
	Type   int  `json:"type" form:"type"`
	UserId uint `json:"user_id" form:"user_id"`
}

// 每日活跃汇总
type ReqActivePreDay struct {
	GameId          uint   `json:"game_ids" form:"game_ids"`
	BeginDate       string `json:"begin_date" form:"begin_date"`       // 开始日期 2019-05-06
	EndDate         string `json:"end_date" form:"end_date"`           // 结束日期 2019-05-06
	GuildGuid       string `json:"guild_guid" form:"guild_guid"`       // 行会名字
	LimitSeconds    uint   `json:"limit_seconds" form:"limit_seconds"` // --上线时长（默认在线30分钟以上算活跃）
	GcDeleted       uint   `json:"gc_deleted" form:"gc_deleted"`       // 0:正式  1：测试区删档角色(game center删除的玩家数据)
	UserId          uint   `json:"user_id" form:"user_id"`             // 用户id
	SummaryType     uint   `json:"summary_type" form:"summary_type"`   // --0:按日期汇总  1：按行会明细
	MinLevel        int    `json:"min_level" form:"min_level"`         // --参与统计的最小等级
	HwidUniq        int    `json:"hwid_uniq" form:"hwid_uniq"`         // --0:正常统计  1:按机器码去重
	RegisterMerchId string `json:"register_merch_id" form:"register_merch_id"`
	db.ReqList
}

type ReqActiveList struct {
	GameId          uint   `json:"game_ids" form:"game_ids"`
	BeginDate       string `json:"begin_date" form:"begin_date"`       // 开始日期 2019-05-06
	EndDate         string `json:"end_date" form:"end_date"`           // 结束日期 2019-05-06
	GuildGuid       string `json:"guild_guid" form:"guild_guid"`       // 行会名字
	LimitSeconds    uint   `json:"limit_seconds" form:"limit_seconds"` // --上线时长（默认在线30分钟以上算活跃）
	GcDeleted       uint   `json:"gc_deleted" form:"gc_deleted"`       // 0:正式  1：测试区删档角色(game center删除的玩家数据)
	UserId          uint   `json:"user_id" form:"user_id"`             // 用户id
	RegisterMerchId string `json:"register_merch_id" form:"register_merch_id"`
	db.ReqList
}

type ReqActiveChart struct {
	ReqCommon
	ReqCommonTime
}
type ReqOnlineChart struct {
	ReqCommon
	ReqCommonTime
}
type ReqChartCommon struct {
	Interval int  `json:"interval" form:"interval"`
	Type     int  `json:"type" form:"type"`
	UserId   uint `json:"user_id" form:"user_id"`
}
type ReqRegChart struct {
	Interval    int    `json:"interval" form:"interval"`
	MerchantIds string `json:"merchant_ids" form:"merchant_ids"`
	UserId      uint   `json:"user_id" form:"user_id"`
	ReqCommonTime
}
type ReqPayChart struct {
	ReqChartCommon
	ReqCommon
	ReqCommonTime
}
