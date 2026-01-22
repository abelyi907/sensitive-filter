package router

import (
	"Server/common"
	fMiddleware "Server/framework/middleware"

	"Server/servers/Check/internal/v1.0/config"
	"Server/servers/Check/internal/v1.0/router/private"
	"Server/servers/Check/internal/v1.0/router/public"
	"github.com/gin-gonic/gin"
)

func NewRouter() *gin.Engine {
	gin.SetMode(config.Config.App.GinMode)

	// 根路由及通用中间件
	r := gin.New()

	r.Use(fMiddleware.Recovery())
	// r.Use(fMiddleware.Logger())
	r.Use(fMiddleware.Cors(config.Config.App.CorsDomain))
	// r.Use(fMiddleware.TrimFormSpaceMiddleware())

	// 基础分组路由
	baseGroup := r.Group(common.RouterVersion)

	// 公共接口路由,不登陆也可以任意调用
	public.Router(baseGroup.Group("public"))

	// 平台后台路由， 需要登陆
	private.Router(baseGroup.Group("private"))

	return r
}
