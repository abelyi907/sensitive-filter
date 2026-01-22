package constant

import (
	"Server/framework/mq_watermill"
	"github.com/gin-gonic/gin"
)

type CallBackFunc func(ctx *gin.Context, receive *mq_watermill.Msg, param string) error

// 开服计划状态字段
type OpenServerPlanStatus struct {
	WaitInstall string
	Installing  string
	WaitOpen    string
	Succeed     string
	Failed      string
	Canceled    string
}

var OpenServerPlanState OpenServerPlanStatus

func init() {
	// 开服计划状态字段
	OpenServerPlanState.WaitInstall = "wait_install"
	OpenServerPlanState.Installing = "installing"
	OpenServerPlanState.WaitOpen = "wait_open"
	OpenServerPlanState.Succeed = "succeed"
	OpenServerPlanState.Failed = "failed"
	OpenServerPlanState.Canceled = "canceled"

}
