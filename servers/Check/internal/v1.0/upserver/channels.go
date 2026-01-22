/**
 * @Author: wyj
 * @Date: 2023/12/13 11:42
 * @Description:
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package upserver

import (
	"Server/common"
	"Server/framework/utils"
	"fmt"
	"github.com/gin-gonic/gin"
	"net/url"
)

func GetChannelsList(ctx *gin.Context, params url.Values) (any, error) {
	urls := fmt.Sprintf("%s%s", common.PayCenterServer, "/channels/list?"+params.Encode())
	return utils.HttpGet(ctx, urls)
}
func UpdateChannel(ctx *gin.Context, data map[string]interface{}) (any, error) {
	urls := fmt.Sprintf("%s%s", common.PayCenterServer, "/channels/update")
	return utils.HttpPost(ctx, urls, data)
}
