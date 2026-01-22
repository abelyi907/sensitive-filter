package middleware

import (
	"Server/framework/limiter"
	"time"

	"github.com/gin-gonic/gin"
)

// Limiter 限流中间件
func LimiterByIp(duration time.Duration, num int) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 限流
		if !limiter.New(duration, num, c.ClientIP()).Allow() {
			c.AbortWithStatusJSON(429, gin.H{
				"Code": 429,
				"Msg":  "访问过于频繁",
			})
			return
		}
		c.Next()
	}
}

// Limiter 限流中间件
func LimiterByFlag(duration time.Duration, num int, flag string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 限流
		if !limiter.New(duration, num, "limiter_"+flag).Allow() {
			c.AbortWithStatusJSON(429, gin.H{
				"Code": 429,
				"Msg":  "访问过于频繁",
			})
			return
		}
		c.Next()
	}
}
