package utils

import (
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/gogf/gf/v2/util/grand"
)

// 生成唯一流水号
func CreateSerialNumber() string {
	return gtime.Now().Format("YmdHis") + gconv.String(grand.N(1000, 9999))
}
