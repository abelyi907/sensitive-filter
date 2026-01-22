package dao

import (
	"Server/framework/db"
	"database/sql/driver"
	"encoding/json"

	"github.com/gogf/gf/v2/util/gconv"
	"gorm.io/gorm"
)

// 钉钉启用时的配置
type GameInformDD struct {
	Secret  string `json:"secret"`  // 加签时的加签密钥
	Url     string `json:"url"`     // 发送的url
	Enable  bool   `json:"enable"`  // 是否启用钉钉
	Keyword string `json:"keyword"` // 钉钉关键词
}

// 实现 sql.Scanner 接口，用于从数据库读取数据
func (g *GameInformDD) Scan(value interface{}) error {
	// 将数据库中的值（通常是 []byte 或 string）转换为 GameInformDD
	if err := gconv.Scan(gconv.String(value), &g); err != nil {
		return err
	}
	return nil
}

// 实现 driver.Valuer 接口，用于向数据库写入数据
func (g GameInformDD) Value() (driver.Value, error) {
	// 将 GameInformDD 转换为 JSON 字符串存入数据库
	return json.Marshal(g)
}

type GameInform struct {
	Dd GameInformDD `json:"dd"`
}

type GameReqCreate struct {
	Id             uint           `  json:"id"`
	Name           string         ` json:"name" binding:"required" form:"name" `
	Status         uint           ` json:"status" form:"status"`
	Stage          uint           `  json:"stage" form:"stage"`
	Recommended    bool           `  json:"recommended" form:"recommended"`
	EnablePay      bool           `  json:"enable_pay" form:"enable_pay"`
	OpenTime       string         ` json:"opentime" form:"opentime"`
	ClientVersion  string         ` json:"client_version" form:"client_version"`
	EditionId      uint           ` json:"edition_id" form:"edition_id"`   // 只能在创建时传入，修改时不能更改
	MerchantId     uint           ` json:"merchant_id" form:"merchant_id"` // 只能在创建时传入，修改时不能更改
	UserId         uint           ` json:"user_id" form:"user_id"`         // 只能在创建时传入，修改时不能更改
	EcsId          uint           ` json:"ecs_id" form:"ecs_id"`           // 只能在创建时传入，修改时不能更改
	ServerId       uint           ` json:"server_id" form:"server_id"`     // 对应老服的ID
	Config         map[string]any `json:"config"`                          // 从配置模板里来的实例
	AccessId       string         `json:"access_id" form:"access_id"`      // 自动生成
	AccessKey      string         `json:"access_key" form:"access_key"`    // 自动生成
	WarZoneId      int            `json:"war_zone_id" form:"war_zone_id"`
	Money1         float64        `json:"money1"`
	Money2         float64        `json:"money2"`
	Money3         float64        `json:"money3"`
	Money4         float64        `json:"money4"`
	PayerViewTime  string         `json:"payer_view_time" form:"payer_view_time"`
	Sort           int            `json:"sort" form:"sort"`
	DisableBox     uint           `json:"disable_box" form:"disable_box"`
	MustPhone      bool           `json:"must_phone" form:"must_phone"`
	MustID         bool           `json:"must_ID" form:"must_ID"`
	IdentifierCode string         `json:"identifier_code" form:"identifier_code"`
	Inform         GameInform     `json:"inform" form:"inform"`
	IsShowPayPage  bool           `json:"is_show_pay_page" form:"is_show_pay_page"`
}

type GameListCondition struct {
	Tx                                    *gorm.DB
	ClientVersion                         string
	Status, Stage, Recommended, EnablePay *uint
	EditionIds                            []uint
	EditionName                           string
}

type GameReqOrderSend struct {
	GameId uint `json:"game_id" form:"game_id" binding:"required"`
	// Orders []string `json:"orders" form:"orders" validate:"min=1" msg:"指令不能为空"`
	OrderIds []int `json:"order_ids" form:"order_ids" validate:"min=1" msg:"指令不能为空"`
}

type ReqRestartGame struct {
	Ids         []uint `json:"ids" form:"ids" validate:"min=1" msg:"ID不能为空" binding:"required"`
	IsCleanRisk bool   `json:"is_clean_risk" form:"is_clean_risk"` // 是否要清理当前服的上报的风险数据
}

type ReqCleanRisk struct {
	GameId uint `json:"game_id" form:"game_id"`
	UserId uint `json:"user_id"` // 所有人
}

type ReqSendBroadcast struct {
	Ids          []uint         `json:"ids" form:"ids" validate:"min=1" msg:"ID不能为空" binding:"required"`
	Data         map[string]any `json:"data" form:"data" binding:"required"`
	StartTime    string         `json:"start_time"  form:"start_time"  ` // 开始执行的时间点
	EndTime      string         `json:"end_time" form:"end_time"`        // 结束执行的时间点
	UserId       uint           `json:"user_id" form:"user_id"`
	RedoNum      uint           `json:"redo_num" form:"redo_num" `            // 发多少次
	ReSendNum    uint           `json:"re_send_num" form:"re_send_num" `      // 每次发送的重复条数,每一条会自动间隔500毫秒
	RunStatusKey string         `json:"run_status_key" form:"run_status_key"` // 执行状态标识，用于判断是否已经执行到的状态
	FlagStr      string         `json:"flag_str" form:"flag_str"`             // 任务唯一标识
	RunPreTime   uint           `json:"run_pre_time" form:"run_pre_time"`     // 每次发送的间隔时间，单位秒
	Title        string         `json:"title" form:"title"`                   // 任务标题

}

type ReqCloseService struct {
	Ids []uint `json:"ids" form:"ids" validate:"min=1" msg:"ID不能为空" binding:"required"`
}

type ReqOpenService struct {
	Ids         []uint `json:"ids" form:"ids" validate:"min=1" msg:"ID不能为空" binding:"required"`
	IsCleanRisk bool   `json:"is_clean_risk" form:"is_clean_risk"` //是否清理风险数据
}

type ReqGameGetStatus struct {
	Ids []uint `json:"ids" form:"ids" validate:"min=1" msg:"ID不能为空" binding:"required"`
}
type RspGameGetStatus struct {
	GameId uint `json:"game_id"`
	Code   uint `json:"code"`
}

// 游戏服比例
type ReqGameEditRatio struct {
	Id             uint   `json:"id" form:"id" validate:"min=1" msg:"ID不能为空" binding:"required"`
	Money1         uint   `json:"money1" form:"money1"`
	Money2         uint   `json:"money2" form:"money2" `
	Money3         uint   `json:"money3" form:"money3" `
	Money4         uint   `json:"money4" form:"money4" `
	Money1NickName string `json:"money1_nick_name" form:"money1_nick_name"`
	Money2NickName string `json:"money2_nick_name" form:"money2_nick_name"`
	Money3NickName string `json:"money3_nick_name" form:"money3_nick_name"`
	Money4NickName string `json:"money4_nick_name" form:"money4_nick_name"`
}

// 清除行会信息
type ReqClearGuilds struct {
	GameId uint `json:"game_id" form:"game_id" validate:"min=1" msg:"GameID不能为空" binding:"required"`
	UserId uint `json:"user_id"`
}

// 禁止创建的角色列表
type ReqUpdateBanRoles struct {
	GameId      uint     `json:"game_id" form:"game_id" validate:"min=1" msg:"GameID不能为空" binding:"required"`
	UserId      uint     `json:"user_id"`
	PlayerNames []string `json:"player_names" form:"player_names"` // 多个以逗号分隔
	Type        int      `json:"type" form:"type"`                 //0保留角色名，1保留特殊字符
}

// 批量创建角色
type ReqCreatePlayers struct {
	GameId  uint `json:"game_id" form:"game_id" validate:"min=1" msg:"GameID不能为空" binding:"required"`
	UserId  uint `json:"user_id"`
	Players []struct {
		Account    string `json:"account"  validate:"required" msg:"账号不能为空"`
		PlayerName string `json:"player_name"`
		Job        int    `json:"job" validate:"" msg:"职业值不正确"`
		Gender     int    `json:"gender" validate:"" msg:"性别值不正确"`
	} `json:"players"`
}

// 获取禁止创建的角色列表
type ReqBanRoles struct {
	GameId uint `json:"game_id" form:"game_id" validate:"min=1" msg:"GameID不能为空" binding:"required"`
	UserId uint `json:"user_id"`
	Type   int  `json:"type" form:"type"` // 0保留角色名，1保留特殊字符
}

// 清除行会信息
type ReqClearGuildsCallback struct {
	GameId  uint   `json:"game_id" form:"game_id" validate:"min=1" msg:"GameID不能为空" binding:"required"`
	TrackId string `json:"track_id"`
}

type ReqConsumptionList struct {
	IsOutput  uint `json:"is_output" form:"is_output"`
	MoneyType uint `json:"money_type" form:"money_type"`
	GameId    uint `json:"game_id" form:"game_id"`
	UserId    uint `json:"user_id" form:"user_id"`
}
type ReqSummarySystemConsumptionByRemark struct {
	IsOutput         uint   `json:"is_output" form:"is_output"`   // 0:消耗  1:产出
	MoneyType        uint   `json:"money_type" form:"money_type"` // 1:金币   2:元宝  3:金刚石  4:灵符
	GameId           uint   `json:"game_id" form:"game_id"`
	BeginDate        string `json:"begin_date" form:"begin_date"`
	EndDate          string `json:"end_date" form:"end_date"`
	GuildConsumption int    `json:"guild_consumption" form:"guild_consumption"` // 0：每日消耗  1：每日行会消耗
	GuildGuid        string `json:"guild_guid" form:"guild_guid"`               // 空字符串:全部   00000000-0000-0000-0000-000000000000:未加入行会
	Remark           string `json:"remark" form:"remark"`                       // 多项用逗号分隔
	GcDeleted        uint   `json:"gc_deleted" form:"gc_deleted"`               // 0:正式  1：测试区删档角色(gamecenter删除的玩家数据)
	UserId           uint   `json:"user_id" form:"user_id"`
	RegisterMerchId  string `json:"register_merch_id" form:"register_merch_id"`
}

type ReqDisableBox struct {
	Ids        []uint `json:"ids" form:"ids" validate:"min=1" msg:"ID不能为空" binding:"required"`
	DisableBox uint   `json:"disable_box" form:"disable_box" `
}

type ReqGetStatus struct {
	Ids []uint `json:"ids" form:"ids" validate:"min=1" msg:"ID不能为空" binding:"required"`
}

type ReqGameListForLauncher struct {
	// 多个api共用,不作参数必要性验证
	EditionAccessId  string   `json:"edition_access_id" form:"edition_access_id" `
	EditionAccessIds []string `json:"edition_access_ids" form:"edition_access_ids" `
	UserAccessId     string   `json:"user_access_id" form:"user_access_id" `
	UserAccessIds    []string `json:"user_access_ids" form:"user_access_ids" `
	Keyword          string   `json:"keyword" form:"keyword"` // 搜索的关键字
	VisibleBox       uint     `json:"visible_box" form:"visible_box"`
	IsGameDisableBox uint     `json:"game_disable_box"` // 游戏是否对盒子隐藏 1为隐藏
	EditionIds       []int    `json:"edition_ids" form:"edition_ids"`
	GameIds          []int    `json:"game_ids" form:"game_ids"`
	OrderBy          string   `json:"order_by" form:"order_by"`
	Version          uint     `json:"version" form:"version"`
	EditionTag       string   `json:"edition_tag" form:"edition_tag"`
	Isp              string   `json:"isp" form:"isp"`
}

type GameReqMerge struct {
	AreaID         []int    `json:"area_ids" form:"area_ids" validate:"min=2" msg:"至少选择两个大区ID进行合服" binding:"required"`
	AreaName       []string `json:"area_names" form:"area_names" validate:"min=2" msg:"至少选择两个大区名称进行合服" binding:"required"`
	ServerID       []int    `json:"server_ids" form:"server_ids" validate:"min=2" msg:"至少选择两个大区名称进行合服" binding:"required"`
	ServerName     []string `json:"server_names" form:"server_names" validate:"min=2" msg:"至少选择两个游戏名称进行合服" binding:"required"`
	DBName         []string `json:"db_names" form:"db_names" validate:"min=2" msg:"至少选择两个游戏名称进行合服" binding:"required"`
	IsMasterServer []int    `json:"is_master_server" form:"is_master_server" validate:"min=2" msg:"是否主服数据不正确" binding:"required"` // 只能有一个为1,其余为0
	PlanDate       string   `json:"plan_date" form:"plan_date"`
}

type RspGameForLauncherEditionUrls struct {
	EditionId           uint   `json:"edition_id"`            // 版本ID
	OfficialSiteUrl     string `json:"official_site_url"`     // 官方地址
	LauncherDownloadUrl string `json:"launcher_download_url"` // 登陆器下载地址
	RechargeUrl         string `json:"recharge_url"`          // 充值地址
	Isp                 string `json:"isp"`                   // 渠道标识
	RegUrl              string `json:"reg_url"`               // 注册地址
}

type RspGameDxd struct {
	GameId    uint   ` json:"game_id"`
	LoginIp   string `json:"login_ip"`
	LoginPort uint   `json:"login_port"`
}

type GameForLauncher struct {
	Id                uint    `json:"id"`
	Name              string  `json:"name" `
	Status            uint    `json:"status" `
	Stage             uint    `json:"stage" `
	Recommended       bool    `json:"recommended" `
	EnablePay         bool    `json:"enable_pay" `
	OpenTime          string  `json:"opentime" `
	EditionId         uint    `json:"edition_id"`
	Money1            float64 `json:"money1"`
	Money2            float64 `json:"money2"`
	Money3            float64 `json:"money3"`
	Money4            float64 `json:"money4"`
	RunServerIP       string  `json:"run_server_ip"`
	RunServerPort     int     `json:"run_server_port"`
	PayerViewTime     string  `json:"payer_view_time"`
	PayerViewTimeDiff int64   `json:"payer_view_time_diff"`
	EngineType        uint    `json:"engine_type"`
	DxdEnable         bool    `json:"dxd_enable"`
	MustID            bool    `json:"must_id"`
	MustPhone         bool    `json:"must_phone"`
	MasterGameId2     uint    `json:"master_game_id2"`
	// DxdEnabled        bool        `json:"dxd_enabled"`
	Dxd    *RspGameDxd `json:"dxd"`
	Config *struct {
		Config GameConfigTemplate `json:"config"`
	} `json:"config"`
	Ecs *struct {
		Name      string `json:"name"`
		PrivateIp string `json:"private_ip"`
		PublicIp  string `json:"public_ip"`
	} `json:"ecs"`
}

type RspGameForLauncher struct {
	CdnList    []string `json:"cdn_list"`
	RestApiUrl struct {
		Reg                         string `json:"reg"`                               // 注册地址
		SendPhoneCode               string `json:"send_phone_code"`                   // 发送手机验证码地址
		CheckIdentity               string `json:"check_identity"`                    // 校验身份证地址
		ResetPassword               string `json:"reset_password"`                    // 重置密码地址
		BindIdentityCard            string `json:"bind_identity_card"`                // 实名绑定
		FastGetAccount              string `json:"fast_get_account"`                  // 获取快速注册账号
		FastRegister                string `json:"fast_register"`                     // 快速注册
		BindPhoneNoCode             string `json:"bind_phone_no_code"`                // 手机绑定去掉验证码
		PlayerPayingGameAdd         string `json:"player_paying_game_add"`            // 玩家最近在玩游戏
		ThirdPartyInsCallBackInGame string `json:"third_party_ins_call_back_in_game"` // 第三方充值领取物品时的回调地址
	} `json:"rest_api_url"`
	NavigationUrl struct {
		RegUrl             string `json:"reg_url"`              // 注册地址
		OfficialDomain     string `json:"official_domain"`      // 官方地址
		PayUrl             string `json:"pay_url"`              // 充值地址
		PasswordUrl        string `json:"password_url"`         // 找回密码地址
		CustomerServiceUrl string `json:"customer_service_url"` // 客服地址
		RealNameUrl        string `json:"real_name_url"`        // 实名认证地址

	} `json:"navigation_url"`
	DeXunDun struct {
		Key string `json:"key"`
	} `json:"de_xun_dun"` // 系统自用的德讯盾
	Editions []struct {
		Id                 uint   `json:"id"`
		AccessId           string `json:"access_id"`
		Name               string `json:"name"`
		UrlExeNew          string `json:"url_exe_new"`
		Mark               string `json:"mark"`
		IsNew              bool   `json:"is_new"`
		IsRecommend        bool   `json:"is_recommend"`
		Tags               string `json:"tags"`
		AccountPlatform    string `json:"account_platform"`
		UpdateFileUrl      string `json:"update_file_url"`
		CloudIp            string `json:"cloud_ip"`
		CloudPort          uint   `json:"cloud_port"`
		EngineType         uint   `json:"engine_type"`
		MergeShowToEdition string `json:"merge_show_to_edition"`
		User               struct {
			AccessId string `  json:"access_id"`
		} `json:"user"`

		UrlMobile []struct {
			Apk   string `json:"apk"`
			Ipa   string `json:"ipa"`
			PkgId uint   `json:"pkg_id"`
			Pkg   struct {
				Name string `json:"name"`
			}
		} `json:"url_mobile"`
		Urls     []RspGameForLauncherEditionUrls `json:"urls"`
		WarZones []struct {
			Id          uint              `json:"id"`
			WarZoneName string            `json:"war_zone_name"`
			Description string            `json:"description"`
			Games       []GameForLauncher `json:"games"`
		} `json:"war_zones"`
	} `json:"editions"`
}

type GameListInternalRsp struct {
	Id            uint         `json:"id"`
	Name          string       `json:"name" `
	Status        uint         `json:"status" `
	Stage         uint         `json:"stage" `
	Recommended   bool         `json:"recommended" `
	OpenTime      db.LocalTime `json:"opentime"`
	EnablePay     bool         `json:"enable_pay" `
	EditionId     uint         `json:"edition_id"`
	MerchantId    uint         `json:"merchant_id"`
	UserId        uint         `json:"user_id"`
	EcsId         uint         `json:"ecs_id"`
	AccessId      string       `json:"access_id"`
	WarZoneId     int          `json:"war_zone_id"`
	Money1        float64      `json:"money1"`
	Money2        float64      `json:"money2"`
	Money3        float64      `json:"money3"`
	Money4        float64      `json:"money4"`
	PayerViewTime db.LocalTime `json:"payer_view_time"`
	IsOnline      bool         `json:"is_online"`
	Sort          int          `json:"sort"`
	WarZone       struct {
		Id          uint   `json:"id"`
		WarZoneName string `json:"name"`
	} `json:"war_zone"`
	Config any `json:"config"`
	Ecs    struct {
		PublicIp string `json:"public_ip"`
	} `json:"ecs"`
	db.CUD
}

type ClearTestGameDBRes struct {
	RetCode int `json:"ret_code"`
}
