/**
 * @Author: yinxi
 * @Date: 2023/9/28 21:19
 * @Description:
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package public

import (
	"Server/framework/rest/wrap"

	"Server/servers/Check/internal/v1.0/controller/tool_server"
	"github.com/gin-gonic/gin"
)

func Router(g *gin.RouterGroup) {
	g.Static("/resources", "./resources")
	g.Any("/tests_http", wrap.GinGorm(tool_server.TestHttp)) // 测试请求

}
