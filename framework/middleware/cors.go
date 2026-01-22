/**
 * @Author: yinxi
 * @Date: 2023/8/28 18:09
 * @Description: 跨域中间件
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package middleware

import (
	"Server/framework/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// 处理跨域请求
func Cors(clientList []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		origin := c.Request.Header.Get("Origin") // 请求头部
		if origin != "" {
			var client string
			for _, v := range clientList {
				if strings.Contains(origin, v) {
					client = origin
					break
				}
			}
			if len(client) > 0 {
				c.Header("Access-Control-Allow-Origin", client)
				c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
				c.Header("Access-Control-Allow-Headers", "Origin, X-Requested-With, Content-Type,User-Agent,Referer, Accept, Authorization,Basehost")
				c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Cache-Control, Content-Language, Content-Type")
				c.Header("Access-Control-Allow-Credentials", "true")

				if method == "OPTIONS" {
					c.AbortWithStatus(http.StatusNoContent)
				}
				defer utils.Recover(c)
				c.Next()
			}
		} else {
			c.Next()
		}
	}
}
