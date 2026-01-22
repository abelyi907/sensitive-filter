package upserver

import (
	"Server/common"
	"Server/framework/utils"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/url"
)

func GetOrderList(ctx *gin.Context, params url.Values) (any, error) {
	urls := fmt.Sprintf("%s%s", common.PayCenterServer, "/payments/list?"+params.Encode())

	return utils.HttpGet(ctx, urls)
}
