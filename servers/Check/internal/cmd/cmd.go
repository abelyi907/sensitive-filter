package cmd

import (
	"Server/framework/app"
	"Server/framework/cli"
	"Server/framework/log"
	"Server/framework/rest/request"
	"Server/framework/utils"
	"Server/framework/validate"
	"context"
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"Server/servers/Check/internal/v1.0/config"
	gocache "github.com/abelyi907/go-cache"
	"github.com/gin-gonic/gin"
	"github.com/gogf/gf/v2/util/gconv"
	reuse "github.com/libp2p/go-reuseport"
)

// 停止计划任务的执行
func closeCron() {

}

// 关闭服务
func closeServer(ctx *gin.Context, server *http.Server) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
	<-quit
	log.Info(ctx, "接收到关闭服务的信号...")
	ctx2, cancelFunc := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancelFunc()

	// 开始关闭计划任务
	closeCron()

	// 开始关闭web服务
	if err := server.Shutdown(ctx2); err != nil {
		log.Info(ctx, "服务关闭出错:%v", err.Error())
	} else {
		log.Info(ctx, "web服务完成关闭")
	}

	// 等待所有服务全部关闭后再退出

	log.Info(ctx, "计划任务完成关闭")

	// 等待所有mq任务完成
	cli.Wg.Wait()
	log.Info(ctx, "所有mq任务完成")

	log.Info(ctx, "所有服务已关闭成功")
}

func Heart(ctx *gin.Context) {
	for {
		nums := runtime.NumGoroutine()
		msg := "当前协程数量->" + gconv.String(nums)
		log.Infof(ctx, msg)

		// 如果协程量过多，侧发送消息
		if nums > 200 {
			msg = fmt.Sprintf("平台中协程数量过多，当前值:%s,服务器IP:%s", gconv.String(nums), utils.GetLocalIP())
			log.Infof(ctx, msg)
			_ = utils.Notice(ctx, "", msg)
		}
		time.Sleep(time.Minute * 3)
	}

}
func InitCache(ctx *gin.Context) {
	log.Info(ctx, "初始化缓存框架")
	Entity, err := gocache.NewCache(gocache.CacheConfig{
		Type:          gocache.RedisCacheType,
		RedisAddr:     config.Config.Redis.Host + ":" + gconv.String(config.Config.Redis.Port),
		RedisPassword: config.Config.Redis.Pass,
		RedisDB:       gconv.Int(config.Config.Redis.Name),
		PrefixKey:     "mk_logic_cache:",
	})
	if err != nil {
		panic(err)
	}
	cli.Cache = Entity
}

/**
 * Run
 *  @Description:	启动服务器
 *  @param cfg		服务器配置
 *  @param r		服务器路由
 */
func Run(cfg app.Config, r *gin.Engine) {
	ctx := request.CreateCtx()
	InitCache(ctx)
	validate.RegisterValidation()
	validate.Init()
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
		if len(cfg.CertFiles) > 0 && len(cfg.KeyFiles) > 0 {
			log.Info(ctx, "启动 HTTPS 服务成功，监听端口：%v", cfg.Port)

			certCount := len(cfg.CertFiles)
			server.TLSConfig = &tls.Config{
				Certificates: make([]tls.Certificate, certCount),
			}
			for i := 0; i < certCount; i++ {
				var err error
				server.TLSConfig.Certificates[i], err = tls.LoadX509KeyPair(cfg.CertFiles[i], cfg.KeyFiles[i])
				if err != nil {
					log.Fatal(ctx, "加载 SSL 证书 %v， %v 失败：%v", cfg.CertFiles[i], cfg.KeyFiles[i], err)
					panic(err)
				}
			}
			err = server.ListenAndServeTLS("", "")
		} else {
			log.Info(ctx, "启动 HTTP 服务成功，监听端口：%v", cfg.Port)
			if err = server.Serve(ln); err != nil {
				log.Info(ctx, "启动 HTTP 服务失败，监听端口：%v", cfg.Port)
				panic(err)
			}
		}

	}()

	go Heart(ctx)

	// 关闭服务
	closeServer(ctx, server)

}
