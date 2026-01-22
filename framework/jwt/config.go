/**
 * @Author: yinxi
 * @Date: 2023/8/28 13:49
 * @Description: JWT配置结构
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package jwt

type Config struct {
	Expire      int    `yaml:"Expire"`      // 过期时间，秒
	ReferExpire int    `yaml:"ReferExpire"` // 刷新时间，秒
	Secret      string `yaml:"Secret"`
	Issuer      string `yaml:"Issuer"`
}
