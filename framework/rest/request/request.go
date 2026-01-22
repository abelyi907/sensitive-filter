package request

import (
	"Server/common"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gogf/gf/v2/crypto/gmd5"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/util/gconv"
)

// 实例化一个gf.request实例
func Entity(ctx *gin.Context) *ghttp.Request {
	r := new(ghttp.Request)
	r.Request = ctx.Request
	return r
}

func GetTrackId(ctx *gin.Context) string {
	if ctx == nil {
		return ""
	}
	ut := ctx.Value(common.TrackId)
	ctx.Set(common.TrackId, ut)
	return gconv.String(ut)
}

func CreateCtx() *gin.Context {
	ctx := &gin.Context{}
	ut := createTaskId()
	ctx.Set(common.TrackId, ut)
	return ctx
}

// 重置随机字符串
func ResetCtxTrackId(ctx *gin.Context) *gin.Context {
	ut := createTaskId()
	ctx.Set(common.TrackId, ut)
	return ctx
}
func createTaskId() string {
	trackId := gmd5.MustEncryptString(gconv.String(time.Now().UnixNano()))
	return trackId[:12]
}
