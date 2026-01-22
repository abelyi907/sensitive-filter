package log

import (
	"context"
	"fmt"
	"time"

	"github.com/gogf/gf/v2/util/gconv"
	"gorm.io/gorm/logger"
)

type GormLogger struct {
	logWriter logWriter
}

func (gl *GormLogger) LogMode(logger.LogLevel) logger.Interface {
	return nil
}

func (gl *GormLogger) Info(ctx context.Context, msg string, data ...any) {
	msg = "[" + gconv.String(ctx.Value("trackId")) + "] " + msg
	gl.logWriter.info(msg, data...)
}

func (gl *GormLogger) Warn(ctx context.Context, msg string, data ...any) {
	msg = "[" + gconv.String(ctx.Value("trackId")) + "] " + msg
	gl.logWriter.warn(msg, data...)
}

func (gl *GormLogger) Error(ctx context.Context, msg string, data ...any) {
	msg = "[" + gconv.String(ctx.Value("trackId")) + "] " + msg
	gl.logWriter.fatal(msg, data...)
}

func (gl *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (sql string, rowsAffected int64), err error) {
	elapsed := time.Since(begin)
	sql, rows := fc()
	// msg := "[" + gconv.String(ctx.Value("trackId")) + "] [rows:%d]"
	msg := fmt.Sprintf("[%s] [rows:%d] %.2f ms sql==>%s", gconv.String(ctx.Value("trackId")), rows, elapsed.Seconds()*1000, sql)
	if err != nil {
		gl.logWriter.warn(msg, rows, err)
	} else {
		gl.logWriter.info(msg)
	}
}
