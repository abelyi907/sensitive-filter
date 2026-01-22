package middleware

import (
	"bytes"

	"github.com/gin-gonic/gin"
)

type AccessLogWriter struct {
	gin.ResponseWriter
	Body *bytes.Buffer
}

func (w AccessLogWriter) Write(p []byte) (int, error) {
	if n, err := w.Body.Write(p); err != nil {
		return n, err
	}
	return w.ResponseWriter.Write(p)
}
