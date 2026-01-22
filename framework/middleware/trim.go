package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"io/ioutil"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func TrimMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 处理 Query 参数
		processQueryParams(c)

		// 处理 Form 表单
		processFormData(c)

		// 处理 JSON Body
		processJSONBody(c)

		c.Next()
	}
}

func processQueryParams(c *gin.Context) {
	queryParams := c.Request.URL.Query()
	for key, values := range queryParams {
		for i, v := range values {
			values[i] = strings.TrimSpace(v)
		}
		queryParams[key] = values
	}
	c.Request.URL.RawQuery = queryParams.Encode()
}

func processFormData(c *gin.Context) {
	if err := c.Request.ParseForm(); err == nil {
		postForm := c.Request.PostForm
		for key, values := range postForm {
			for i, v := range values {
				values[i] = strings.TrimSpace(v)
			}
			postForm[key] = values
		}
	}
}

func processJSONBody(c *gin.Context) {
	contentType := c.Request.Header.Get("Content-Type")
	if strings.HasPrefix(contentType, "application/json") {
		var body []byte
		var err error

		if c.Request.Body != nil {
			body, err = ioutil.ReadAll(c.Request.Body)
			if err != nil {
				c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
				return
			}
			defer func(Body io.ReadCloser) {
				_ = Body.Close()
			}(c.Request.Body)

			// 处理 JSON 内容
			if processed, ok := trimJSON(body); ok {
				c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(processed))
			} else {
				c.Request.Body = ioutil.NopCloser(bytes.NewBuffer(body))
			}
		}
	}
}

func trimJSON(body []byte) ([]byte, bool) {
	var data interface{}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, false
	}

	// 递归处理 JSON 字段
	processJSONData(data)

	processed, err := json.Marshal(data)
	if err != nil {
		return nil, false
	}
	return processed, true
}

func processJSONData(data interface{}) {
	switch v := data.(type) {
	case map[string]interface{}:
		for key, val := range v {
			if str, ok := val.(string); ok {
				v[key] = strings.TrimSpace(str)
			} else {
				processJSONData(val) // 递归处理嵌套结构
			}
		}
	case []interface{}:
		for i, item := range v {
			if str, ok := item.(string); ok {
				v[i] = strings.TrimSpace(str)
			} else {
				processJSONData(item) // 递归处理数组元素
			}
		}
	}
}
