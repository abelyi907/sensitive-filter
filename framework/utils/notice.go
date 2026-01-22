package utils

import (
	"Server/framework/log"
	"github.com/gin-gonic/gin"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gclient"
	"github.com/gogf/gf/v2/util/gconv"
	"time"
)

var DDAccessToken string          // 钉钉机器人access_token,每个项目在初始化时赋值
var DDImportantAccessToken string // 钉钉机器人access_token(接收重要信息),每个项目在初始化时赋值

// 发送重要通知内容
func NoticeImportant(ctx *gin.Context, content string) error {
	return NoticeSend(ctx, content, DDImportantAccessToken)
}

// 给钉钉发送消息
func NoticeDD(ctx *gin.Context, content string) error {
	return NoticeSend(ctx, content, DDAccessToken)
}

// 给钉钉发送消息
func NoticeSend(ctx *gin.Context, content, token string) error {
	url := "https://oapi.dingtalk.com/robot/send?access_token=" + token
	body := g.Map{
		"msgtype": "text",
		"text": map[string]string{
			"content": "[mk]" + content,
		},
	}
	rsp, err := g.Client().Header(map[string]string{
		"Content-Type": "application/json;charset=utf-8",
	}).Post(ctx, url, gconv.String(body))

	defer func(rsp *gclient.Response) {
		_ = rsp.Close()
	}(rsp)
	if err != nil {
		return log.Error(ctx, err, "钉钉发送消息失败,url:%s ,err:%s", url, err.Error())
	}

	message := rsp.ReadAllString()
	log.Infof(ctx, "钉钉发送消息成功url:%s , :%s", url, message)

	return nil

}

// 发送消息
func Notice(ctx *gin.Context, messageType string, content string) error {
	err := Retry(3, time.Second*1, func() error {
		return NoticeDD(ctx, content)
	})

	return err

}
