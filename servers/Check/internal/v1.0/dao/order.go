package dao

import (
	"Server/framework/db"
)

type OrderListReq struct {
	List            db.ReqList
	UserName        string   `json:"user_name" form:"user_name"` // 开发者账号
	SortKey         []string `json:"sort_key" form:"sort_key"`
	SortVal         []string `json:"sort_val" form:"sort_val"`
	UserId          uint     `json:"user_id" form:"user_id"`
	IsMayCompensate *bool    `json:"is_may_compensate" form:"is_may_compensate"` // 是否可以补偿
	DateTimeStart   string   `json:"datetime_start" form:"datetime_start"`
	DateTimeEnd     string   `json:"datetime_end" form:"datetime_end"`
	PaidStart       string   `json:"paid_start" form:"paid_start"`
	PaidEnd         string   `json:"paid_end" form:"paid_end"`
	GameName        string   `json:"game_name" form:"game_name"` // 游戏名称
	EditionName     string   `json:"edition_name" form:"edition_name"`
	OrderNumber     string   `json:"order_number" form:"order_number"`   // 订单号
	Account         string   `json:"account" form:"account"`             // 玩家账号
	Status          string   `json:"status" form:"status"`               // 订单状态
	TransNo         string   `json:"trans_no" form:"trans_no"`           // 交易流水号
	Num             int      `json:"num" form:"num"`                     // 货币数量
	DeliverGoods    *bool    `json:"deliver_goods" form:"deliver_goods"` // 是否发货
	MoneyType       int      `json:"money_type" form:"money_type"`       // 货币类型
	PayChannel      int      `json:"pay_channel" form:"pay_channel"`     // 支付渠道
	PlayerName      string   `json:"player_name" form:"player_name"`     // 角色名称
	GameId          uint     `json:"game_id" form:"game_id"`
	GameIds         uint     `json:"game_ids" form:"game_ids"`
	EditionIds      uint     `json:"edition_ids" form:"edition_ids"`
	EditionIdList   *string  `json:"edition_id_list" form:"edition_id_list"` //版本ID列表
	GameIdList      *string  `json:"game_id_list" form:"game_id_list"`       //游戏ID列表
	Isp             string   `json:"isp" form:"isp"`
	RegisterMerchID string   `json:"register_merch_id" form:"register_merch_id"` // 玩家账号注册来源   mk(登陆器),54box   web(通行证)
	Period          *uint    `json:"period" form:"period"`                       //0:今日  1：本周  2：本月
}

type ReqOrderDeliver struct {
	OrderNumber string `json:"order_number" validate:"required" msg:"订单号不能为空" form:"order_number"`
	UserId      uint   `json:"user_id"   msg:"用户ID不能为空"  `
}

type OrderListRsp struct {
	Count     int           `json:"count"`
	Page      int           `json:"page"`
	PageSize  int           `json:"page_size"`
	PageCount int           `json:"page_count"`
	List      []interface{} `json:"list"`
}

type OrderListItem struct {
	Id            uint   `json:"id"`
	MerchantId    uint   `json:"merchant_id"`
	MerchantName  string `json:"merchant_name"`
	OrderNumber   string `json:"order_number"`
	PayAmount     int64  `json:"pay_amount"`
	Platform      string `json:"platform"`
	Amount        int64  `json:"amount"`
	Currency      string `json:"currency"`
	PayerCurrency string `json:"payer_currency"`
	Status        string `json:"status"`
	PaidAt        string `json:"paid_at"`
	CreatedAt     string `json:"created_at"`
}

type ReqUpdateMayCompensate struct {
	DateTimeStart   string   `json:"datetime_start" form:"datetime_start"`
	DateTimeEnd     string   `json:"datetime_end" form:"datetime_end"`
	OrderNumbers    []string `json:"order_numbers" form:"order_numbers"` // 订单号列表
	UserId          uint     `json:"user_id" form:"user_id"`
	GameId          uint     `json:"game_id" form:"game_id"`
	IsMayCompensate bool     `json:"is_may_compensate" form:"is_may_compensate"` // 是否可以补偿
}
