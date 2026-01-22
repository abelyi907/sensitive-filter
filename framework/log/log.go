/**
 * @Author: yinxi
 * @Date: 2023/8/28 13:26
 * @Description: 日志系统，用于记录业务日志
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package log

import (
	"Server/framework/rest/request"
	"errors"
	"fmt"

	"github.com/gin-gonic/gin"
)

func Debug(ctx *gin.Context, format string, args ...any) {
	Channel.Log.debug("["+request.GetTrackId(ctx)+"] "+format, args...)
}

func Info(ctx *gin.Context, format string, args ...any) {
	Channel.Log.info("["+request.GetTrackId(ctx)+"] "+format, args...)
}

func Infof(ctx *gin.Context, format string, args ...any) {
	Channel.Log.info("["+request.GetTrackId(ctx)+"] "+format, args...)
}

func Warn(ctx *gin.Context, format string, args ...any) {
	Channel.Log.warn("["+request.GetTrackId(ctx)+"] "+format, args...)
}
func Warnf(ctx *gin.Context, format string, args ...any) {
	Channel.Log.warn("["+request.GetTrackId(ctx)+"] "+format, args...)
}

func EWarnf(ctx *gin.Context, format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	Channel.Log.warn("[" + request.GetTrackId(ctx) + "] ")
	return errors.New(msg)
}

func Error(ctx *gin.Context, error error, format string, args ...any) error {
	logC := ""
	if error != nil {
		logC += " error:" + error.Error()
	}
	Channel.Log.warn("["+request.GetTrackId(ctx)+"] "+logC, args...)
	return errors.New(fmt.Sprintf(format, args...))

}

func Fatal(ctx *gin.Context, fmt string, args ...any) {
	Channel.Log.fatal(fmt, args...)
}
