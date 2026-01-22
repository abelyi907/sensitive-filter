package tool_server

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func TestHttp(ctx *gin.Context, tx *gorm.DB, req *reqTest) (any, error) {
	var rsp = map[string]any{}

	formMap := make(map[string]any)
	if ctx.Request.Method == "POST" {
		if err := ctx.ShouldBindBodyWithJSON(&formMap); err != nil {
			rsp["error"] = "解析内容失败:" + err.Error()
		}
	}

	rsp["method"] = ctx.Request.Method
	rsp["body"] = formMap
	rsp["header"] = ctx.Request.Header
	rsp["query"] = ctx.Request.URL.Query()

	return rsp, nil

}
