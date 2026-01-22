package dao

type ReqInformSendDD struct {
	Url     string `json:"url"`
	Secret  string `json:"secret"`   // 签名方式
	KeyWord string `json:"key_word"` // 关键字方式
	Content string `json:"content"`
}

type RspInformSendDD struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}
