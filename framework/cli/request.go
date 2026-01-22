package cli

import (
	"Server/framework/db"
	slog "Server/framework/log"
	"Server/framework/rest/request"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gogf/gf/v2/encoding/gurl"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"github.com/sirupsen/logrus"
)

var AllRoutes []*gin.RouteInfo

type AccessLogWriter struct {
	gin.ResponseWriter
	Body *bytes.Buffer
}

func RequestStart(ctx *gin.Context) {
	logger := slog.Channel.Acc
	bodyWriter := &AccessLogWriter{Body: bytes.NewBufferString(""), ResponseWriter: ctx.Writer}
	ctx.Writer = bodyWriter
	uri := ctx.Request.RequestURI
	startTime := time.Now()
	ctx.Set("start_time", startTime)
	method := ctx.Request.Method
	ip := ctx.ClientIP()
	dataByte, err := ctx.GetRawData()
	if err != nil {
		slog.Fatal(ctx, "%v", err)
		return
	}
	fields := logrus.Fields{
		"req":    gstr.SubStr(string(dataByte), 0, 500),
		"ip":     ip,
		"method": method,
		"uri":    uri,
	}
	trackId := "[" + request.GetTrackId(ctx) + "] "
	if method != "OPTIONS" {
		logger.Console.WithFields(fields).Info(trackId + "[接收到请求]")
		logger.File.WithFields(fields).Info(trackId + "[接收到请求]")
	}

	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(dataByte)) // 下层还能读取

	uri, _ = gurl.Decode(uri)

}

// 压缩json字符串成一行
func CompressJson(s string) string {
	b, _ := json.MarshalIndent(s, "", "")
	s = string(b)
	s = strings.ReplaceAll(s, `\n\t\"`, `"`)
	s = strings.ReplaceAll(s, `\n`, ``)
	s = strings.ReplaceAll(s, `\"`, `"`)
	s = strings.ReplaceAll(s, `\t{`, `{`)
	s, _ = gregex.ReplaceString(`^"|"$`, ``, s)
	s, _ = gregex.ReplaceString(`\:[\s]+`, `:`, s)
	return s
}

// 给 ctx 添加属性
func AddAttrForCtx(ctx *gin.Context, key string, value any) {
	ctx.Set(key, value)
}

// 从 ctx 获取属性
func GetAttrForCtx(ctx *gin.Context, key string) any {
	rsp, _ := ctx.Get(key)
	return rsp
}

func RequestEnd(ctx *gin.Context, res string) {
	logger := slog.Channel.Acc
	duration := "0ms"
	endTime := time.Now()
	startTime, getFlag := ctx.Get("start_time")
	if getFlag {
		duration = fmt.Sprintf("%v ms ", endTime.Sub(gtime.NewFromStr(gconv.String(startTime)).Time).Milliseconds())
	}

	status := ctx.Writer.Status()
	ip := ctx.ClientIP()
	dataByte, _ := ctx.GetRawData()
	method := ctx.Request.Method
	fields := logrus.Fields{
		"req":    gstr.SubStr(string(dataByte), 0, 500),
		"res":    gstr.SubStr(res, 0, 500),
		"ip":     ip,
		"status": status,
		"method": method,
		"uri":    ctx.Request.RequestURI,
	}
	trackId := "[" + request.GetTrackId(ctx) + "] "
	if method != "OPTIONS" {
		id := GetAttrForCtx(ctx, "log_track_id")
		if (method == "POST" || method == "PUT" || method == "DELETE") && gconv.Int(id) > 0 {
			db.Query(ctx).Table("user_operate_logs").Where("id", id).Update("response_json", res)
		}

		if status == http.StatusOK {
			logger.Console.WithFields(fields).Info(trackId + "[处理请求成功] " + duration)
			logger.File.WithFields(fields).Info(trackId + "[处理请求成功] " + duration)
		} else {
			logger.Console.WithFields(fields).Warn(trackId + "[处理请求失败] " + duration)
			logger.File.WithFields(fields).Warn(trackId + "[处理请求失败] " + duration)
		}
	}
}
