/**
 * @Author: abel
 * @Date: 2023/12/27 10:56
 * @Description: 全局常量定义
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package common

import "time"

// 认证字段名称
const AuthFieldName = "account"
const AuthFieldId = "id"
const MerchantId = "merchant_id"
const UserType = "user_type"
const UserSalt = "salt"
const SubUserFlag = "sub_user_flag"
const ParentId = "parent_id"
const TrackId = "trackId"
const WsUser = "ws_user" // 当前用户在ws中的唯一标识
const LoginToken = "login_token"
const IsSuperAdmin = "is_super_admin" // 是否超级管理员

// 内部服务地址
const (
	PayCenterServer = "http://localhost:35901/v1.0/public" // 暂时不用

)

// 平台标识
const (
	PlatformMk  = iota + 1 // 官方
	PlatformXG             // 星光
	PlatformSdo            // 盛大
)

// 黑白名单类型
const (
	ListTypeWhite = iota + 1 // 白名单
	ListTypeBlack            // 黑名单
)

const (
	MerchantListShapeFlat = iota + 1
	MerchantListShapeTree
)

// 黑白名单值类型
const (
	ListValTypeAccount     = iota + 1 // 账号
	ListValTypeIp                     // IP
	ListValTypeMachineCode            // 机器码
)

const (
	EcsBelongTypeOfficial = iota // 官方
	EcsBelongTypeDev             // 开发者
)

// 云服务器类型
const (
	EcsServerTypeGc = iota + 2
	EcsServerTypeDb
)
const (
	TxtServerStatusNormal = iota
	TxtServerStatusFail
)

const (
	DictionaryQuickNum = "home_shortcut_count_max"
)

const (
	ShengDaAppid     = "791000665"
	ShengDaAppsecret = "a6b1051d7a85e01bf1a0b9c8a2a7920a"
)
const (
	AesKey = "FB4228A14B4B4D29B420FDD203C76D02"
	AesIv  = "1234a67890b23456"
)

// 引擎类型
const (
	EngineTypeLua = 0
	EngineTypeTxt = 1
)

// 允许的账号平台
var AccountPlatforms = []string{"5pk", "mk"}

var (
	RouterVersion                                               = "v1.0"
	MqExchangeToQueueRoutingPayMsg                              = "pay_center_pay_result_pay_result"
	MqExchangeToQueueRoutingNoticeMsg                           = "ExNotice_Notice_notice_result"
	MqExchangeToQueueRoutingOPenServerPlanPreTask               = "ExNotice_open_server_plan_pre_task"
	MqExchangeToQueueRoutingOPenServerPlanOpenTask              = "ExNotice_open_server_plan_open_task"
	MqExchangeToQueueRoutingCreateEdition                       = "ExNotice_create_edition"
	MqExchangeToQueueRoutingInitMicroInit                       = "ExNotice_micro_init"
	MqExchangeToQueueRoutingMessageMsg                          = "ExNotice_Message_message_result"
	MqExchangeToQueueRoutingWs                                  = "ExNotice_ws"
	MqExchangeToQueueRoutingMessage                             = "ExMessage"
	MqExchangeToQueueRoutingToolServiceFeedback                 = "ExNotice_Notice_tool_tool_service_feedback"
	MqExchangeToQueueRoutingToolServiceFeedbackLogService       = "ExNotice_Notice_tool_tool_service_feedback_log_service"
	MqExchangeToQueueRoutingToolServiceFeedbackUpdateGameStatus = "ExNotice_Notice_tool_tool_service_feedback_update_game_status"
	HttpPost                                                    = "POST"
	HttpGet                                                     = "GET"
	ExchangeNameToolService                                     = "tool_service"
	ExchangeNamePayCenter                                       = "pay_center"
	ExchangeNameOpenServerPlan                                  = "open_server_plan"
	ExchangeNameCreateEdition                                   = "create_edition"                           // 交换机创建版本
	ExchangeNameInitMicroEnd                                    = "init_micro_end"                           // 交换机更新微端
	ExchangeNameWs                                              = "ws"                                       // 用于发布ws消息的交换机名
	QueueNameToolServiceFeedback                                = "tool_service_feedback"                    // 工具服务返回的队列名称
	QueueNameToolServiceFeedbackLogService                      = "tool_service_feedback_log_service"        // 工具服务产生的日志进入日志服务器
	QueueNamePayResult                                          = "pay_result"                               // 支付结构发送的queue名
	QueueNameMessage                                            = "message"                                  // 站内信发送的queue名
	QueueNameWs                                                 = "ws"                                       // 用于发布ws消息的queue名
	QueueNameOpenServerPlanPreTask                              = "open_server_plan_pre_task"                // 开服计划预热队列
	QueueNameOpenServerPlanOpenTask                             = "open_server_plan_open_task"               // 开服计划队列
	QueueNameGameInterfaceOrder                                 = "game_interface_order"                     //
	QueueNameOpenServerPlanUpdateGameStatus                     = "open_server_plan_open_update_game_status" // 开服计划队列调用插件成功后更新游戏状态
	QueueNameCreateEdition                                      = "create_edition"                           // 创建版本队列
	QueueNameInitMicroEnd                                       = "init_micro_end"                           // 更新微端队列
	RedisOpenServerPlanOpenTime                                 = "open_server_plan:open_time"               // 开服计划开服时间
	RedisAccessIdSet                                            = "AccessIdListSet"                          // 已生成的AccessId集合，防重复
	RedisOpenServerPlanPreTime                                  = "open_server_plan:pre_time"                // 开服计划预开服时间
	RedisOpenServerPlanGameServerNum                            = "open_server_plan:game_server_num:%d"      // 开服计划 %d云服务器的ID,
	RedisMergeServerPlan                                        = "merge_server_plan:merge_game"             // 合服计划
	RedisKeyBlackWhiteList                                      = "black_white_list_zset"                    // 黑白名單管理zset
	RedisAccountPassErrNum                                      = "account_pass_err_num_%s_%s"               // 账号密码错误次数
	RedisUserRegIp                                              = "redis_user_reg_ip:%s"                     // 用户注册的ip
	RedisShortUrl                                               = "short_url:%s"                             // 短地址
	RedisCreateEditionTask                                      = "create_edition_task:%s:%d"                // 创建版本任务
	RedisAccountPassErrNumExpireTime                            = 180                                        // redis相关key过期时间
	RedisEngineVersionUpdate                                    = "engine_version_update:%d"                 // 引擎版本更新
	RedisEngineVersionUpdateExpireTime                          = time.Minute * 10                           // redis相关key过期时间
	RedisUpdateMkCodeVersion                                    = "update_mk_code_version"                   // 更新mkCode版本
	RedisMicroEndUpdate                                         = "micro_end_update:%s"                      // 微端更新
	RedisExpendOutputListExcel                                  = "expend_output_list_excel:%s"              // 产出消虚导出
	RedisMicroEndInit                                           = "micro_end_init:%s"                        // 微端初始化
	RedisLimiterPrefix                                          = "limiter:%s"
	RedisMqMsg                                                  = "mq_msg"
	RedisGameClearGuildProxyDoneFlag                            = "game_clear_guilds_callback_done:%d"    // 清除行会成功回调成功标志
	RedisUserUpdatePasswdTimestamp                              = "user_update_passwd_timestamp:%d"       // 用户修改密码时间，以方便控制操作
	RedisAdminUserUpdatePasswdTimestamp                         = "admin_user_update_passwd_timestamp:%d" // Admin用户修改密码时间，以方便控制操作
	TaskNameFlag                                                = "task_name_flag"
	PasswordRegx                                                = "^(?![0-9]+$)(?![a-zA-Z]+$)[0-9A-Za-z]{6,16}$" // 密码正则
	TaskDoSuccessFlag                                           = "success"                                      // 插件执行包含有的成功的标识
	TaskOpenServerPlanPre                                       = "open_server_plan_pre_task"                    // 插件任务：开服计划预热任务
	TaskOpenServerPlanOpen                                      = "open_server_plan_open_task"                   // 插件任务：开服计划正式开服
	TaskGameInterfaceOrder                                      = "game_interface_order"                         // 插件任务：游戏接口命令
	TaskGameRestart                                             = "game_restart"                                 // 插件任务：重启游戏
	TaskGameClearGuilds                                         = "game_clear_guilds"                            // 插件任务：清除行会信息
	TaskUserOffline                                             = "user_offline"                                 // 让tools用户下线
	TaskGameCloseService                                        = "game_close_service"                           //  游戏关闭服务
	TaskGameOpenService                                         = "game_open_service"                            //  游戏开启服务
	TaskGameGetStatus                                           = "game_get_status"                              //  游戏获取状态
	TaskGameStop                                                = "game_stop"                                    //  停止游戏
	TaskGameChangeEdition                                       = "game_change_edition"                          //  游戏服更改版本
	TaskGameDelete                                              = "game_delete"                                  //  删除游戏
	TaskCreateEdition                                           = "create_edition"                               // 创建版本
	TaskInitMicroEnd                                            = "micro_init"                                   // 版本初始化
	LauncherPack                                                = "launcher_pack"                                // 登陆器打包
	LauncherDel                                                 = "launcher_del"                                 // 删除登陆器
	EditionDefaultPkgName                                       = "mk"
	PanicError                                                  = "Panic Error:"
	SmsSendCodePhone                                            = "sms_send_code:phone:%s" // 发送短信验证码的手机号,记录有效期
	SmsSendCodeVal                                              = "sms_send_code:code:%s"  // 发送短信验证码值,记录有效期
	Success                                                     = "success"
	Failed                                                      = "failed"
	Pre                                                         = "pre"
	Open                                                        = "open"
	MergeGame                                                   = "merge_game"
	CancelTaskPlanPre                                           = "cancel_task_plan_pre"       // 取消开服计划预热任务标识
	CancelTaskPlanOpen                                          = "cancel_task_plan_open"      // 取消正式开服计划任务标识
	CancelTaskMergeGame                                         = "cancel_task_merge_game"     // 取消合服计划任务标识
	CancelTaskCreateEdition                                     = "cancel_task_create_edition" // 取消创建版本标识
	CancelTaskInitMicroEnd                                      = "cancel_task_init_micro_end" // 取消更新微端标识
	CancelTaskDel                                               = "cancel_task_del"            // 取消时执行删除任务标识
	PassportApiDbName                                           = "mk_passport_api.dbo."
	WarZoneServerContent                                        = "war_zone_server_content"
	CrontabTaskNameOpenPlan                                     = "crontab_task_open_plan"
	CrontabTaskNameCleanBlackWhiteList                          = "clean_black_white_list"
	CrontabTaskNameUpdateCodeVersion                            = "update_mk_code_version"
	CrontabTaskNameGameMerge                                    = "gameMerge"
	CrontabTaskNameRunTask                                      = "run_auto_task"
	CrontabTaskNameReshipment                                   = "run_auto_reshipment"
	CrontabTaskNameCheckTxtServer                               = "check_txt_server_status"
	CrontabTaskNameCheckHealth                                  = "check_txt_server_health"
	CrontabTaskNameClearDb                                      = "clearDb"
	AccountPlatform5pk                                          = "5pk" // 5pk账号平台标识
	AccountPlatform5pkValue                                     = "4"   // 5pk账号平台标识对应的值(需要与字典中的保持一致)
	AccountPlatformMkValue                                      = "1"   // mk平台标识对应的值(需要与字典中的保持一致)
	AccountPlatformSeparator                                    = "#~^" // 账号平台分隔符
	PlatformNameMk                                              = "mk"
	PlatformName5pk                                             = "5pk"
	UserTempBanLogin                                            = "user_temp_ban_login" //临时禁止用户登陆的标识
	UserLoginHeartbeat                                          = "user_login_heartbeat"
	WebHeartbeat                                                = "web_heartbeat"
	ProxyToolHeartbeat                                          = "proxy_tool_heartbeat"
	ProxyToolHeartbeatFlag                                      = "proxy_tool"
	WebHeartbeatFlag                                            = "web"
	RunNoticeGameServer                                         = "run_notice_game_server" // 运行向游戏服务器发送公告

	PassportUserPasswordRule = "^(?![0-9]+$)[0-9A-Za-z]{6,16}$" // 密码正则

	InformDD     = "dd"
	HeartbeatTTl = time.Second * 190
)
