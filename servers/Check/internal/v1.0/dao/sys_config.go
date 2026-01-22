package dao

type ReqSysConfig struct {
}
type ReqUpdateSysConfig struct {
	Data []struct {
		Key  string `json:"key" form:"key" validate:"required" msg:"key不能为空"`
		Val  string `json:"val" form:"val"`
		Name string `json:"name" form:"name"`
	} `json:"data" form:"data"`
}
