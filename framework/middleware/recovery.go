package middleware

import (
	slog "Server/framework/log"
	"Server/framework/rest/response"
	"errors"
	"runtime"

	"github.com/gin-gonic/gin"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				const size = 64 << 10
				buf := make([]byte, size)
				buf = buf[:runtime.Stack(buf, false)]
				slog.Warn(c, string(buf))
				response.Error(c, errors.New("server error"))
			}
		}()
		c.Next()
	}
}
