package common

import (
	"Server/framework/utils"
	"fmt"
)

// 用户密码加密秘钥
const userPasswordKey = "MKUserPassword"

// 超级管理员id
const SuperAdminId = 1
const SuperAdminName = "admin"

// 获取加密后的用户密码
func EncryptUserPassword(pwd string) string {
	return utils.MD5String(fmt.Sprintf("%s%s", pwd, userPasswordKey))
}
