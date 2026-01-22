/**
 * @Author: yinxi
 * @Date: 2023/8/28 13:50
 * @Description: REDIS配置结构
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package redis

type Config struct {
	Host               string `yaml:"Host"`
	Port               int    `yaml:"Port"`
	Name               int    `yaml:"Name"`
	Pass               string `yaml:"Pass"`
	TrusteeshipVersion uint   `yaml:"TrusteeshipVersion"`
}
