package sdao

type ReqRequestLog struct {
	UserId        uint   `json:"user_id" form:"user_id"`
	Ip            string `json:"ip" form:"ip"`
	Uri           string `json:"uri" form:"uri"`
	RequestMethod string `json:"request_method" form:"request_method"`
	RequestJson   string `json:"request_json" form:"request_json"` // 请求参数
	HostName      string `json:"host_name" form:"host_name"`
}
