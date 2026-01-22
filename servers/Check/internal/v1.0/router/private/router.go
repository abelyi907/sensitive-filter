package private

import (
	fMiddleware "Server/framework/middleware"

	"github.com/gin-gonic/gin"
)

func Router(g *gin.RouterGroup) {

	g.Use(fMiddleware.TrimMiddleware())

}
