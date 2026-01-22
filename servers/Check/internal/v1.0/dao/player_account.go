package dao

type PlayerAccountReq struct {
	Account   string `json:"Account" form:"Account" name:"账号"`
	EPassword string `json:"EPassword" form:"EPassword" name:"登录密码"`
	AreaId    uint   `json:"AreaID" form:"AreaID" validate:"numeric,gt=0" name:"大区ID" msg:"大区ID必须大于0"`
	ServerId  uint   `json:"ServerID" form:"ServerID" validate:"numeric,gt=0" name:"服务器ID" msg:"服务器ID必须大于0"`
	Channel   string `json:"Channel" form:"Channel" binding:"required" name:"渠道"`
	LoginIp   string `json:"LoginIP" form:"LoginIP" validate:"ip" name:"登录IP" msg:"IP格式不正确"`
	HWID      string `json:"HWID" form:"HWID" binding:"required" name:"机器码"`
	Key       string `json:"Key" form:"Key" binding:"required" name:"密钥"`
	SdkType   uint   `json:"SdkType" form:"SdkType" validate:"numeric,gt=0" name:"平台类型：1官方,2星光,3盛大" msg:"平台类型必须大于0"`
	JsonData  string `json:"JsonData" form:"JsonData" name:"额外json数据"`
	Phone     string `json:"Phone" form:"Phone" name:"手机号"`
	KeepLogin bool   `json:"keep_login" form:"keep_login" name:"是否保持登录暂时是盛大使用"`
}

type PlayerAccountRsp struct {
	UserID   uint   `json:"UserID"`   //用户ID
	Account  string `json:"Account"`  //账号
	Phone    string `json:"Phone"`    //手机号码
	Birthday string `json:"Birthday"` //生日
}

type PlayerAccountJsonData struct {
	Account    string `json:"account"`
	ExtraParam string `json:"extra_param"`
	OldLoginIP string `json:"old_login_ip"`
	AgeStatus  int    `json:"age_status"`
	UserID     string `json:"user_id"`
	Token      string `json:"token"`
	SdkType    int    `json:"sdk_type"`
	Birthday   string `json:"birthday"` //生日
}

// playerAccount模型对应extend扩展字段json内容
type PlayerAccountExtendJson struct {
	Birthday string `json:"birthday"` //生日
}

type XGLoginResData struct {
	UserId       int    `json:"user_id"`
	UserAccount  string `json:"user_account"`
	UserName     string `json:"real_name"`
	Age          int    `json:"age"`
	OverSea      bool   `json:"oversea"`
	IDType       int    `json:"id_type"`
	ID           string `json:"Id"`
	VerifyStatus int    `json:"verify_status"`
	BirthDay     string `json:"birthday"`
}

type XGLoginRes struct {
	Code int            `json:"code"`
	Msg  string         `json:"msg"`
	Data XGLoginResData `json:"data"`
}

type ShengDaTicketVerifyRes struct {
	Code int                        `json:"code"`
	Msg  string                     `json:"msg"`
	Data ShengDaTicketVerifyResData `json:"data"`
}
type ShengDaRes struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data any    `json:"data"`
}

type ShengDaTicketVerifyResData struct {
	UserId any `json:"userid"`
	Phone  any `json:"phone"`
}

type AuthorizedLoginRsp struct {
	UserAccount string `json:"UserAccount"`
	Phone       string `json:"Phone"`
	BirthDay    string `json:"birthday"`
}

type PlayerAccountInsRes struct {
	RetCode int    `json:"ret_code"`
	Msg     string `json:"msg"`
}
