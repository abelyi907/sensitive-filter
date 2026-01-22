/**
 * @Author: yinxi
 * @Date: 2023/8/28 11:54
 * @Description: 日志系统记录器
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package log

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/gogf/gf/v2/os/gtime"
	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/shiena/ansicolor"
	"github.com/sirupsen/logrus"
)

var once sync.Once

// 日志记录器
type logWriter struct {
	Console *logrus.Logger
	File    *logrus.Logger
}

// 日志通道
var Channel struct {
	Log logWriter
	Acc logWriter
	Sql GormLogger
}

// 初始化记录器
func init() {
	Channel.Log = logWriter{
		Console: logrus.New(),
		File:    logrus.New(),
	}
	Channel.Acc = logWriter{
		Console: logrus.New(),
		File:    logrus.New(),
	}
	Channel.Sql = GormLogger{logWriter{
		Console: logrus.New(),
		File:    logrus.New(),
	}}
}

// 配置通道记录器
func Setup(cfg Config) {
	once.Do(func() {
		setupLogger(&Channel.Log, cfg.Level, cfg.LogPath, cfg.Count)
		setupLogger(&Channel.Acc, cfg.Level, cfg.AccPath, cfg.Count)
		setupLogger(&Channel.Sql.logWriter, cfg.Level, cfg.SqlPath, cfg.Count)
	})
}

// 配置日志等级
func setupLogLevel(logger *logrus.Logger, level string) {
	lv, err := logrus.ParseLevel(level)
	if err != nil {
		logger.SetLevel(logrus.InfoLevel)
	} else {
		logger.SetLevel(lv)
	}
}

// 配置控制台记录器
func setupConsoleLogger(logger *logrus.Logger, logLevel string) {
	// 设置输出格式
	format := logrus.TextFormatter{
		ForceColors:            true, // 启用颜色
		DisableLevelTruncation: true, // 启用颜色后，Level会被截断，因此要禁用截断
		PadLevelText:           true, // Level字符长度不一样，此处要求对齐
		FullTimestamp:          true,
		TimestampFormat:        "2006/01/02 15:04:05.000",
	}
	logger.SetFormatter(&format)

	// 设置日志等级
	setupLogLevel(logger, logLevel)

	// 带颜色的控制台输出器
	consoleWriter := ansicolor.NewAnsiColorWriter(os.Stdout)

	// 默认输出到控制台
	logger.SetOutput(consoleWriter)
}

// 配置文件记录器
func setupFileLogger(logger *logrus.Logger, logLevel string, logPath string, logCount uint) {
	// 设置输出格式
	fmtEntity := logrus.TextFormatter{
		ForceColors:     false, // 禁用颜色
		PadLevelText:    true,  // Level字符长度不一样，此处要求对齐
		FullTimestamp:   true,
		TimestampFormat: "2006/01/02 15:04:05.000",
	}
	logger.SetFormatter(&fmtEntity)

	// 设置日志等级
	setupLogLevel(logger, logLevel)

	// 自动分割的文件输出器
	fileWriter, err := rotatelogs.New(
		logPath,
		rotatelogs.WithRotationTime(1*time.Hour),
		rotatelogs.WithRotationCount(logCount))

	// 输出到文件
	if err != nil {
		logger.Warn("创建日志文件记录器失败！")
	} else {
		logger.SetOutput(fileWriter)
	}
}

// 配置记录器
func setupLogger(writer *logWriter, logLevel string, logPath string, logCount uint) {
	setupConsoleLogger(writer.Console, logLevel)
	setupFileLogger(writer.File, logLevel, logPath, logCount)
}

// 输出调试信息
func (writer *logWriter) debug(param string, args ...any) {

	fmt.Println(fmt.Sprintf(getNowStr()+" Debug "+param, args...))
	writer.File.Debugf(param, args...)
}

// 输出普通信息
func (writer *logWriter) info(param string, args ...any) {
	fmt.Println(fmt.Sprintf(getNowStr()+" Info "+param, args...))
	writer.File.Infof(param, args...)
}

// 输出警告信息
func (writer *logWriter) warn(param string, args ...any) {
	fmt.Println(fmt.Sprintf(getNowStr()+" Warn "+param, args...))
	writer.File.Warnf(param, args...)
}

// 输出致命错误
func (writer *logWriter) fatal(param string, args ...any) {
	fmt.Println(fmt.Sprintf(getNowStr()+" Fatal "+param, args...))
	writer.File.Infof(param, args...)
}

func getNowStr() string {
	return gtime.Now().Format("Y-m-d H:i:s")
}
