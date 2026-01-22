package dao

import "Server/framework/db"

type OpenServerPlanReqList struct {
	MerchantId  uint   `  json:"merchant_id" form:"merchant_id"`
	MerchantIds []uint `  json:"merchant_ids" form:"merchant_ids"`
	UserId      uint   `  json:"user_id" form:"user_id"`
	List        db.ReqList
}

type OpenServerPlanReqStateChange struct {
	Id          uint   `  json:"id"  validate:"gte=1" msg:"ID不能为空" form:"id"`
	Target      string `  json:"target" form:"target" validate:"oneof=wait_install wait_open installing succeed failed canceled" msg:"状态值不正确"`
	EventName   string `json:"event_name" form:"event_name"`
	EventId     uint   `json:"event_id" form:"event_id"`
	EventAction string `json:"event_action" form:"event_action"`
	DoRsp       string `json:"do_rsp" form:"do_rsp" ` // 值:failed
	TaskId      uint   `json:"task_id" form:"task_id"`
}

type OpenServerPlanReqCreate struct {
	MerchantId     uint    `  json:"merchant_id"`
	EditionId      uint    `  json:"edition_id"`
	UserId         uint    `  json:"user_id" form:"user_id"`                                                                               // 开发者ID
	EcsId          uint    `  json:"ecs_id" form:"ecs_id" validate:"gte=1" msg:"云服务器不能为空" `                                        // 云服务器ID
	PlanTime       uint    `json:"plan_time"   form:"plan_time" `                                                                          // 计划时间
	ClientVersion  string  `json:"client_version"`                                                                                         // 客户端版本
	GameName       string  `json:"game_name" form:"game_name"`                                                                             // 游戏名称
	IsRecommend    string  `json:"is_recommend" form:"is_recommend"`                                                                       // 是否推荐
	EnableRecharge string  `json:"enable_recharge" form:"enable_recharge"`                                                                 // 能否开启充值
	WarZoneId      int     `json:"war_zone_id" form:"war_zone_id"`                                                                         // 战区ID
	GameStatus     int     `json:"game_status" form:"game_status"`                                                                         // 爆满，空闲，维护
	GameStage      int     `json:"game_stage" form:"game_stage"`                                                                           // 内测1,内测2，公测，封测
	Money1         float64 `json:"money1" form:"money1"`                                                                                   // 金币
	Money2         float64 `json:"money2" form:"money2"`                                                                                   // 元宝
	Money3         float64 `json:"money3" form:"money3"`                                                                                   // 金刚石
	Money4         float64 `json:"money4" form:"money4"`                                                                                   // 灵符
	DisableBox     uint    `json:"disable_box" form:"disable_box"`                                                                         // 是否在盒子中隐藏
	DataServerId   uint    `json:"data_server_id" form:"data_server_id"`                                                                   // 选择数据库服务器的ID
	PayerViewTime  uint    `json:"payer_view_time" validate:"gtfield=PlanTime" msg:"玩家可见时间不能小于开服时间"  form:"payer_view_time"` // 玩家可见时间 validate:"gtfield=plan_time" msg:"玩家可见时间不能小于开服时间"
}

type CheckOpenServerEcsReq struct {
	EcsId             uint   `json:"ecs_id" validate:"gte=1" msg:"云服务器不能为空" form:"ecs_id"` // 云服务器ID
	ServerType        int    `json:"server_type" form:"server_type"`                               // 服务器类型
	InternalGroupName string `json:"internal_group_name" form:"internal_group_name"`               // 内部分组名称
}

type OpenServerEcsCheckRsp struct {
	EcsId         uint    `json:"ecs_id" validate:"gte=1" msg:"云服务器不能为空" form:"ecs_id"` // 云服务器ID
	Name          string  `json:"server_type" form:"server_type"`                               // 服务器类型
	ServerIp      string  `json:"server_ip" form:"server_ip"`                                   // 服务器IP
	DiskFreeGb    float64 `json:"disk_free_gb" form:"disk_free_gb"`                             // 磁盘可用空间
	GcOpenedCount uint    `json:"gc_opened_count" form:"gc_opened_count"`                       // GC已开次数
}

type OpenServerPlanReqUpdate struct {
	Ids            []uint `json:"ids"`
	MerchantId     uint   `  json:"merchant_id"`
	EditionId      uint   `  json:"edition_id"`
	UserId         uint   `  json:"user_id"`
	EcsId          uint   `  json:"ecs_id" form:"ecs_id"`               // 云服务器ID
	DataServerId   uint   `json:"data_server_id" form:"data_server_id"` // 选择数据库服务器的ID
	PlanTime       uint   `json:"plan_time" form:"plan_time"`
	ClientVersion  string `json:"client_version"`                                                                                          // 客户端版本
	GameName       string `json:"game_name" form:"game_name"`                                                                              // 游戏名称
	IsRecommend    string `json:"is_recommend" form:"is_recommend"`                                                                        // 是否推荐
	EnableRecharge string `json:"enable_recharge" form:"enable_recharge"`                                                                  // 能否开启充值
	WarZoneId      int    `json:"war_zone_id" form:"war_zone_id"`                                                                          // 战区ID
	GameStatus     int    `json:"game_status" form:"game_status"`                                                                          // 爆满，空闲，维护
	GameStage      int    `json:"game_stage" form:"game_stage"`                                                                            // 内测1,内测2，公测，封测
	Money1         int    `json:"money1" form:"money1"`                                                                                    // 金币
	Money2         int    `json:"money2" form:"money2"`                                                                                    // 元宝
	Money3         int    `json:"money3" form:"money3"`                                                                                    // 金刚石
	Money4         int    `json:"money4" form:"money4"`                                                                                    // 灵符
	DisableBox     uint   `json:"disable_box" form:"disable_box"`                                                                          // 是否在盒子中隐藏
	PayerViewTime  uint   `json:"payer_view_time" validate:"gtfield=PlanTime" msg:"玩家可见时间不能小于开服时间"   form:"payer_view_time"` // 玩家可见时间
}

type OpenServerPlanReqGameStatusUpdate struct {
	Ids        []uint `json:"ids"`
	UserId     uint   `json:"user_id"`
	GameStatus int    `json:"game_status" form:"game_status"` // 爆满，空闲，维护
}

type OpenServerPlanReqDelete struct {
	Ids    []int `json:"ids"`
	UserId uint  `json:"user_id"`
}

type OpenServerPlanPreCreateDbRes struct {
	RetCode   int    `json:"ret_code"`
	DbName    string `json:"db_name"`
	LogDbName string `json:"log_db_name"`
	// ServerId    int    `json:"server_id"`
	GameId      int  `json:"game_id"`
	ServerIndex int  `json:"server_index"`
	UserId      uint `json:"user_id"`
}

type RspOpenServerPlanPublic struct {
	Id             int          `json:"id"`
	UserId         int          `json:"user_id"`
	OpenTime       db.LocalTime `json:"open_time"`
	PreheatTime    db.LocalTime `json:"preheat_time"`
	EditionId      int          `json:"edition_id"`
	PreStatus      string       `json:"pre_status"`
	Status         string       `json:"status"`
	GameName       string       `json:"game_name"`
	IsRecommend    bool         `json:"is_recommend"`
	EnableRecharge bool         `json:"enable_recharge"`
	WarZoneId      int          `json:"war_zone_id"`
	GameStatus     int          `json:"game_status"`
	GameStage      int          `json:"game_stage"`
	Money1         int          `json:"money1"`
	Money2         int          `json:"money2"`
	Money3         int          `json:"money3"`
	Money4         int          `json:"money4"`
	PayerViewTime  db.LocalTime `json:"payer_view_time"`
	CreatedAt      db.LocalTime `json:"created_at"`
	UpdatedAt      db.LocalTime `json:"updated_at"`
	Edition        struct {
		Name                  string `json:"name"`
		Rate                  int    `json:"rate"`
		Mark                  string `json:"mark"`
		Status                int    `json:"status"`
		UserId                int    `json:"user_id"`
		IsTemplate            bool   `json:"is_template"`
		AccessId              string `json:"access_id"`
		AccessKey             string `json:"access_key"`
		SvnPort               int    `json:"svn_port"`
		SvnIp                 string `json:"svn_ip"`
		FromTemplateId        string `json:"from_template_id"`
		UrlExeNew             string `json:"url_exe_new"`
		UrlApkNew             string `json:"url_apk_new"`
		UrlIpaNew             string `json:"url_ipa_new"`
		IsMicroInit           uint   `json:"is_micro_init"`
		GameServerCodeVersion string `json:"game_server_code_version"`
		CreatedAt             string `json:"created_at"`
		UpdatedAt             string `json:"updated_at"`
		DeletedAt             int    `json:"deleted_at"`
	} `json:"edition"`
	User struct {
		Id          int          `json:"id"`
		Account     string       `json:"account"`
		Password    string       `json:"password"`
		LastLoginIp string       `json:"last_login_ip"`
		Mobile      string       `json:"mobile"`
		MerchantId  int          `json:"merchant_id"`
		Vip         int          `json:"vip"`
		AccessId    string       `json:"access_id"`
		Slat        string       `json:"slat"`
		CreatedAt   db.LocalTime `json:"created_at"`
		UpdatedAt   db.LocalTime `json:"updated_at"`
	} `json:"user"`
	WarZone struct {
		Id          int          `json:"id"`
		WarZoneName string       `json:"war_zone_name"`
		MerchantId  int          `json:"merchant_id"`
		UserId      int          `json:"user_id"`
		CreatedAt   db.LocalTime `json:"created_at"`
		UpdatedAt   db.LocalTime `json:"updated_at"`
	} `json:"war_zone"`
}
