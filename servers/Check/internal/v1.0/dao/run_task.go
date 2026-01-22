package dao

type RunTaskStep struct {
	Nums       uint `json:"nums"`         // 已执行的次数
	RedoNum    uint `json:"redo_num"`     // 发送多少次
	ReSendNum  uint `json:"re_send_num"`  // 每次重发的条数
	RunPreTime uint `json:"run_pre_time"` // 每次执行间隔时间
}
