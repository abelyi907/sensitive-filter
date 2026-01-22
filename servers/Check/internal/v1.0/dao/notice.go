package dao

type ReqNoticeExternal struct {
	Content   string `json:"content" validate:"required" msg:"内容不能为空" form:"content"`
	Timestamp string `json:"timestamp" validate:"required" msg:"时间戳不能为空" form:"timestamp"`
	Sign      string `json:"sign" validate:"required" msg:"签名不能为空" form:"sign"`
}
