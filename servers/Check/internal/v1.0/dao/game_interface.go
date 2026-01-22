package dao

type GameInterfaceReqSort struct {
	Id       uint  `form:"id"   binding:"required"`
	ParentId *uint `json:"parent_id" form:"parent_id"`
	PreId    *uint `json:"pre_id" form:"pre_id"`   // 前一个位置的id,可不传
	NextId   *uint `json:"next_id" form:"next_id"` // 后个位置的id,可不传
}
