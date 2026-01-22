/**
 * @Author: Abel
 * @Date: 2023/8/28 13:19
 * @Description: 开放平台服务器
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package main

import (
	"Server/framework/cli"
	"Server/framework/log"
	"Server/servers/Check/internal/cmd"
	_ "net/http/pprof"

	"Server/servers/Check/internal/v1.0/config"
	"Server/servers/Check/internal/v1.0/router"
)

func main() {
	// utils.GetPProfCPU("OpenPlatformPprof.cpu") // 收集CPU发生性能数据
	// utils.GetPProfHeap("OpenPlatformPprof.heap") // 收集内存发生性能数据
	log.Setup(config.Config.Log)
	cli.Setup(config.Config.Database, config.Config.Redis, config.Config.JWT)

	cmd.Run(config.Config.App, router.NewRouter())

}
