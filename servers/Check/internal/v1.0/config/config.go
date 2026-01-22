/**
 * @Author: yinxi
 * @Date: 2023/8/28 13:22
 * @Description: 开放平台服务器配置
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package config

import (
	"Server/framework/app"
	"Server/framework/db"
	"Server/framework/jwt"
	"Server/framework/log"
	"Server/framework/redis"
	"Server/framework/rest/request"

	"os"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
	"gopkg.in/yaml.v3"
)

var Config struct {
	App      app.Config   `yaml:"App"`
	Log      log.Config   `yaml:"Log"`
	JWT      jwt.Config   `yaml:"JWT"`
	Database db.Config    `yaml:"DataBase"`
	Redis    redis.Config `yaml:"Redis"`
}

type OpenServer struct {
	PreTime int    `yaml:"PreTime"`
	WebKey  string `yaml:"WebKey"`
}

const configPath = "/Check.yaml"

func loadConfig() {
	path, err := os.Getwd()
	ctx := request.CreateCtx()
	if err != nil {
		panic(err)
	}
	path = path + configPath
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(ctx, "加载配置文件失败：%v, %v\n", path, err)
		panic(err)
	}
	if err = yaml.Unmarshal(data, &Config); err != nil {
		log.Fatal(ctx, "解析配置文件失败：%v, %v\n", path, err)
		panic(err)
	}
	g.Cfg().GetAdapter().(*gcfg.AdapterFile).SetFileName(path)

	log.Info(ctx, "加载配置文件成功:"+path)
}

func init() {
	loadConfig()
}
