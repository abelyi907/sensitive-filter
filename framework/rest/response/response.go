/**
 * @Author: yinxi
 * @Date: 2023/8/28 17:35
 * @Description: REST 响应封装
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package response

import (
	"Server/framework/cli"
	"Server/framework/log"
	"Server/framework/rest/request"
	"github.com/gin-gonic/gin"
	"github.com/gogf/gf/v2/util/gconv"
	"net/http"
)

// 基本错误码
const (
	CodeFailure       = iota - 1 // 失败
	CodeSuccess                  // 成功
	CodeError                    // 内部错误
	CodeInvalidParams            // 参数错误
	CodeAuthError                // 鉴权错误
	CodeNoLogin                  // 未登陆错误
	CodeBackend                  // 后台继续执行的状态码（前端显示黄色）
	CodePartSuccess              // 部分成功,有部份失败（前端显示黄色）
)

// 响应结构
type Response struct {
	Code    int    `json:"Code" example:"0"`
	TrackId string `json:"TrackId"`
	Msg     string `json:"Msg" example:"成功"`
	Data    any
}

func (r *Response) Error() string {
	return r.Msg
}

// 响应结果
func Result(c *gin.Context, code int, msg string, data any) {
	trackId := request.GetTrackId(c)
	cli.RequestEnd(c, gconv.String(Response{Code: code, TrackId: trackId, Msg: msg, Data: data}))
	c.JSON(http.StatusOK, Response{Code: code, TrackId: trackId, Msg: msg, Data: data})
}

// 响应系统错误
func Error(ctx *gin.Context, err error) {
	Result(ctx, CodeError, "内部错误", err.Error())
	log.Warnf(ctx, "[Response]:[%s]%s, %s", ctx.Request.Method, ctx.Request.URL.String(), err.Error())
	ctx.Abort()
}

// 响应参数错误
func InvalidParams(c *gin.Context, err error) {

	Result(c, CodeInvalidParams, err.Error(), "")
	c.Abort()
}

// 响应业务失败
func Failure(c *gin.Context, err error) {
	Result(c, CodeFailure, err.Error(), "")
	c.Abort()
}

// 自定义code相应失败
func FailureCode(c *gin.Context, code int, msg string, data any) {
	Result(c, code, msg, data)
	c.Abort()
}

// 响应业务成功
func Success(c *gin.Context, data any) {
	Result(c, CodeSuccess, "", data)
}
