package app

import (
	"Server/framework/log"
	"Server/framework/rest/request"
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	reuse "github.com/libp2p/go-reuseport"
)

// 关闭服务
func closeServer(ctx *gin.Context, server *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	<-quit
	log.Info(ctx, "接收到关闭服务的信号...")
	ctx2, cancelFunc := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelFunc()

	// 开始关闭web服务
	if err := server.Shutdown(ctx2); err != nil {
		log.Info(ctx, "服务关闭出错:"+err.Error())
	}

	// 开始关闭计划任务
	log.Info(ctx, "所有服务已关闭成功")
}

/**
 * Run
 *  @Description:	启动服务器
 *  @param cfg		服务器配置
 *  @param r		服务器路由
 */
func Run(cfg Config, r *gin.Engine) {
	ctx := request.CreateCtx()

	// 创建监听
	ln, err := reuse.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Info(ctx, "Failed to listen: %v", err)
		panic(err)
	}
	fmt.Println("启动 HTTP 服务成功，监听端口:", cfg.Port)
	server := &http.Server{
		//Addr:           ":" + cfg.Port,
		Handler:        r,
		ReadTimeout:    time.Duration(cfg.ReadTimeout) * time.Second,
		WriteTimeout:   time.Duration(cfg.WriteTimeout) * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	go func() {
		if err = server.Serve(ln); err != nil {
			log.Info(ctx, "启动 HTTP 服务失败，监听端口：%v", cfg.Port)
			panic(err)
		}

		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(ctx, "启动服务失败：%v", err)
			panic(err)
		}
	}()

	closeServer(ctx, server)
}
