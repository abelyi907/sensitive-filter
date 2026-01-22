package utils

import (
	"Server/framework/log"
	"github.com/agclqq/goencryption"
	"github.com/gin-gonic/gin"
	"github.com/gogf/gf/v2/text/gstr"
	"strings"
)

// 解密des
func DesDecrypt(ctx *gin.Context, str, slat string) string {
	str = gstr.Replace(str, ".", "/")
	str = gstr.Replace(str, "_", "+")

	// 补齐长度，4的倍数
	bs := len(str) % 4
	if bs != 0 {
		str = str + strings.Repeat("=", 4-bs)
	}
	rsp, err := goencryption.EasyDecrypt("DES/ECB/ZERO/Base64", str, slat, "")
	if err != nil {
		_ = log.Error(ctx, err, "解密失败:"+str)
		return ""
	}
	return strings.Trim(rsp, "\x00\x04")

}

// 解密des
func DesEncrypt(ctx *gin.Context, str string, slat string) string {
	str, err := goencryption.EasyEncrypt("DES/ECB/ZERO/Base64", str, slat, "")
	if err != nil {
		_ = log.Error(ctx, err, "加密失败:"+str)
		return ""
	}
	str = gstr.Replace(str, "/", ".")
	str = gstr.Replace(str, "+", "_")
	str = gstr.Replace(str, "=", "")
	return str
}
