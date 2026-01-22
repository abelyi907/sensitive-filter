package dao

import (
	sdao "Server/dao"
	"Server/framework/db"
)

type EditionCreateSvnRes struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data string `json:"data"`
}

type ReqEditionAssignUser struct {
	EditionId uint `json:"edition_id" form:"edition_id" validate:"required" msg:"版本ID不能为空"`
	UserId    uint `json:"user_id" form:"user_id" validate:"required" msg:"用户ID不能为空"`
}

type ReqEditionVisibleBox struct {
	EditionId  uint `json:"edition_id" form:"edition_id" validate:"required" msg:"版本ID不能为空"`
	VisibleBox uint `json:"visible_box" form:"visible_box"`
}

type ReqEditionIsNew struct {
	EditionId uint `json:"edition_id" form:"edition_id" validate:"required" msg:"版本ID不能为空"`
	IsNew     bool `json:"is_new" form:"is_new"`
}
type ReqEditionIsRecommend struct {
	EditionId   uint `json:"edition_id" form:"edition_id" validate:"required" msg:"版本ID不能为空"`
	IsRecommend bool `json:"is_recommend" form:"is_recommend"`
}

type ReqEditionAccountPlatform struct {
	EditionId       uint   `json:"edition_id" form:"edition_id" validate:"required" msg:"版本ID不能为空"`
	AccountPlatform string `json:"account_platform" validate:"required" msg:"平台值不能为空" form:"account_platform"`
}

type ReqEditionEditTags struct {
	EditionId uint `json:"edition_id" form:"edition_id" validate:"required" msg:"版本ID不能为空"`
	Tags      bool `json:"tags" form:"tags"`
}

// 更新引擎版本
type ReqChangeEngineVersion struct {
	EditionId       uint `json:"edition_id" form:"edition_id" validate:"required" msg:"版本ID不能为空"`
	EngineVersionId uint `json:"engine_version_id" form:"engine_version_id" validate:"required" msg:"引擎版本ID不能为空"`
	IsConfirm       bool `json:"is_confirm" form:"is_confirm"` // 用户已确认
}

type ReqPayPlatform struct {
	EditionId   uint `json:"edition_id" form:"edition_id" validate:"required" msg:"版本ID不能为空"`
	PayPlatform struct {
		Pay003 struct {
			AppId     string `json:"app_id" form:"app_id"`
			Key       string `json:"key" form:"key"`
			AreaId    int    `json:"area_id" form:"area_id"` // 分区的id
			Account   string `json:"account" form:"account"` //登陆的账号
			Sort      uint   `json:"sort" form:"sort"`
			PayEnable uint   `json:"pay_enable" form:"pay_enable"`
			WxEnable  uint   `json:"wx_enable" form:"wx_enable"`
			AliEnable uint   `json:"ali_enable" form:"ali_enable"`
		} `json:"pay003" form:"pay003"`
		HaoPay struct {
			Account   string `json:"account" form:"account"` //登陆的账号
			MchId     string `json:"mch_id" form:"mch_id"`
			Key       string `json:"key" form:"key"`
			Sort      uint   `json:"sort" form:"sort"`
			PayEnable uint   `json:"pay_enable" form:"pay_enable"`
			WxEnable  uint   `json:"wx_enable" form:"wx_enable"`
			AliEnable uint   `json:"ali_enable" form:"ali_enable"`
		} `json:"haopay" form:"haopay"`
	} `json:"pay_platform"  form:"pay_platform"`
}

type RspChangeEngineVersion struct {
	RetCode int    `json:"ret_code"` // 负数：不允许更改  0：可更改  1：可更改有警告
	Message string `json:"message"`
}

type RspEditionAssignUser struct {
	Flag int `json:"flag"` // 0成功, 1版本不存在,2用户不存在
}

type EditionUpdateReq struct {
	db.ReqId
	sdao.EditionCreateReq
}

// 向玩玩WWBox推送的数据
type EditionWWBoxReq struct {
	OfficialSiteUrl     string `json:"url"`
	RechargeUrl         string `json:"rechargeUrl"`
	LauncherDownloadUrl string `json:"downloadUrl"`
}

type EditionDeleteReq struct {
	Ids []int `json:"ids" form:"ids" validate:"required" msg:"版本id不能为空"`
}

type EditionUpdateUrlReq struct {
	Apk   string `json:"apk" form:"apk"`
	Ipa   string `json:"ipa" form:"ipa"`
	PkgId uint   `json:"pkg_id" form:"pkg_id"` // 分包标识
}

type EngineDbs struct {
	EngineVersion string `json:"engine_version"`
	TestDbName    string `json:"test_db_name"`
}

type EditionListDevEdition struct {
	CdnList  []string    `json:"cdn_list"`
	EngineDb []EngineDbs `json:"engine_db"`
	Editions []struct {
		Id                    uint    `json:"id"`
		Name                  string  `json:"name" search:"true"`
		Rate                  float64 `json:"rate"`
		Logo                  string  `json:"logo"`
		Mark                  string  `json:"mark"`
		Status                int     `json:"status"`
		UserId                uint    `json:"user_id"`     // 开发者ID，当为0时，表示为管理员创建
		IsTemplate            bool    `json:"is_template"` // 是否为模板
		AccessId              string  `json:"access_id"`
		AccessKey             string  `json:"access_key"`
		SvnPort               uint    `json:"svn_port"`
		SvnIp                 string  `json:"svn_ip"`
		FromTemplateId        string  `json:"from_template_id"`
		UrlExeNew             string  `json:"url_exe_new"`
		GameServerCodeVersion string  `json:"game_server_code_version"`
		// UrlApkNew      string  `json:"url_apk_new"`
		// UrlIpaNew      string  `json:"url_ipa_new"`
		UrlMobile []struct {
			Apk string `json:"apk"`
			Ipa string `json:"ipa"`
			Pkg struct {
				Name string `json:"name"`
			} `json:"pkg"`
		} `json:"url_mobile"`

		CreatedAt string `json:"created_at"`
		UpdatedAt string `json:"updated_at"`
		DeletedAt string `json:"deleted_at"`
	} `json:"editions"`
}

type ReqUserSelf struct {
}

type RspUserSelf struct {
	Account     string `gorm:"column:account" json:"account" `
	LastLoginIp string `gorm:"column:last_login_ip" json:"last_login_ip" `
	Mobile      string `gorm:"column:mobile;type" json:"mobile" `
	AccessId    string `gorm:"column:access_id" json:"access_id"`
}
