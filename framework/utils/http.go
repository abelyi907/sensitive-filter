/**
 * @Author: yinxi
 * @Date: 2023/10/9 14:14
 * @Description:
 *
 * Copyright (c) 2023 by MK Game Studio, All Rights Reserved.
 */
package utils

import (
	"Server/framework/db"
	"Server/framework/log"
	"Server/framework/rest/request"
	"Server/framework/rest/response"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/gclient"
	"github.com/gogf/gf/v2/os/gfile"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
)

const httpTimeOut = time.Second * 10

// 发送内部api的POST请求
func HttpPost(ctx *gin.Context, url string, data map[string]any) (any, error) {
	content, err := Post(ctx, url, nil, data)
	if err != nil {
		return nil, err
	}

	return formatRsp(content)
}

// 发送一个http请求
func Post(ctx *gin.Context, url string, headers map[string]string, data any, timeOut ...uint) (any, error) {
	log.Infof(ctx, "开始post请求的url:%s, header: %s, data:%s", url, gconv.String(headers), gconv.String(data))
	timeOutNum := httpTimeOut
	if len(timeOut) > 0 && timeOut[0] > 0 {
		timeOutNum = time.Second * time.Duration(timeOut[0])
	}

	client := g.Client().Timeout(timeOutNum)

	if headers == nil {
		headers = map[string]string{}
		headers["Content-Type"] = "application/json"
	}

	client = client.Header(headers)

	content, err := client.Post(ctx, url, data)
	if err != nil {
		return "", log.Error(ctx, err, "发送POST请求失败")
	}
	defer func(content *gclient.Response) {
		if err = content.Close(); err != nil {
			log.Warn(ctx, "关闭POST请求失败:"+err.Error())
		}
	}(content)
	rsp := content.ReadAllString()
	log.Infof(ctx, "post请求的url:%s, 结果:%s", url, rsp)
	return rsp, nil
}

// 发送一个http请求, method: POST/GET/PUT/DELETE
func RequestUrl(ctx *gin.Context, method, url string, headers map[string]string, data map[string]any, timeOut ...uint) (any, error) {
	log.Infof(ctx, "开始post请求的url:%s, header: %s, data:%s", url, gconv.String(headers), gconv.String(data))
	// 设置超时时间
	timeOutNum := time.Second * 5
	if len(timeOut) > 0 && timeOut[0] > 0 {
		timeOutNum = time.Second * time.Duration(timeOut[0])
	}

	payload := strings.NewReader(gconv.String(data))

	client := &http.Client{Timeout: timeOutNum}
	err := error(nil)
	var req *http.Request
	// 判断是GET请求还是其他请求
	if method == "GET" {
		req, err = http.NewRequest(method, url, nil)
	} else {
		req, err = http.NewRequest(method, url, payload)
	}

	if err != nil {
		fmt.Println(err)
		return "", err
	}

	// 当header不为空时，循环添加到header中
	if len(headers) > 0 {
		for k, v := range headers {
			req.Header.Add(k, v)
		}
	} else {
		req.Header.Add("Content-Type", "application/json")
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, log.Error(ctx, err, "发送POST请求失败: %s", err.Error())
	}

	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			_ = log.Error(ctx, err, "关闭请求失败: %s", err.Error())
		}
	}(res.Body)

	body, err := ioutil.ReadAll(res.Body)
	if err != nil {
		return "", err
	}
	log.Infof(ctx, "post请求的url:%s, 结果:%s", url, gconv.String(body))
	return gconv.String(body), nil
}

// 发送内部api的Get请求
func HttpGet(ctx *gin.Context, url string) (any, error) {
	content, _, err := Get(ctx, url)
	if err != nil {
		return nil, err
	}
	return formatRsp(content)
}

// 发送一个Get请求
func Get(ctx *gin.Context, url string, data ...interface{}) (string, int, error) {
	content, err := g.Client().ContentJson().Timeout(httpTimeOut).Get(ctx, url, data...)
	if err != nil {
		return "", 403, err
	}
	defer func(content *gclient.Response) {
		if err = content.Close(); err != nil {
			log.Warn(ctx, "关闭GET请求失败:"+err.Error())
		}
	}(content)

	return content.ReadAllString(), content.StatusCode, nil

}

// 发送一个Get请求
func GetOfTimeOut(ctx *gin.Context, url string, timeOut time.Duration, data ...interface{}) (string, int, error) {
	content, err := g.Client().ContentJson().Timeout(timeOut).Get(ctx, url, data...)
	if err != nil {
		_ = log.Error(ctx, nil, "请求失败:%s,%s", url, err.Error())
		return "", 403, err
	}

	defer func(content *gclient.Response) {
		if err = content.Close(); err != nil {
			log.Warnf(ctx, "关闭GET请求失败url:%s  ,err:%s", url, err.Error())
		}
	}(content)
	rsp := content.ReadAllString()
	log.Infof(ctx, "请求的url:%s,  结果:%s", url, rsp)

	return rsp, content.StatusCode, nil

}

func DownloadFile(ctx *gin.Context, url, savePath string) error {

	rsp, code, err := Get(ctx, url)
	if err != nil {
		return fmt.Errorf("下载文件%s失败:%s", url, err.Error())
	}
	if code != 200 {
		return errors.New("下载文件不正确")
	}
	if err = gfile.PutContents(savePath, rsp); err != nil {
		return err
	}
	return nil
}

func formatRsp(content any) (any, error) {
	result := &response.Response{}
	if err := gconv.Scan(content, &result); err != nil {
		return nil, err
	}
	if result.Code != 0 {
		return nil, errors.New(gconv.String(result.Data))
	}
	return result.Data, nil
}

// 设置内部api的url,当是列表时,需要设置sort_key和sort_val等
func SetListUrl(param url.Values, req *db.ReqList) url.Values {
	param.Add("sort_key", gconv.String(req.SortKey))
	param.Add("sort_val", gconv.String(req.SortVal))
	param.Add("search_key", gconv.String(req.SearchKey))
	param.Add("page_size", gconv.String(req.PageSize))
	param.Add("page", gconv.String(req.PageIndex))

	return param
}

// 下载文件
func DownLoadFile(ctx *gin.Context, url, savePath string) error {

	rsp, code, err := Get(ctx, url, savePath)
	if err != nil {
		log.Warnf(ctx, "下载文件失败:%s,err:%s", url, err.Error())
		return fmt.Errorf("下载文件%s失败:%s", url, err.Error())
	}
	if code != 200 {
		log.Warnf(ctx, "下载文件不正确:%s,%s", url, rsp)
		return errors.New("下载文件不正确")
	}
	if err = gfile.PutContentsAppend(savePath, rsp); err != nil {
		log.Warnf(ctx, "保存文件失败:%s", err.Error())
		return fmt.Errorf("保存文件失败:%s", err.Error())
	}
	return err

}

// 获取最后的url，如果这个url有跳转的话，返回最终的url
func GetLastUrl(url string) string {
	ctx := request.CreateCtx()
	resp, err := http.Get(url)
	defer func(Body io.ReadCloser) {
		err = Body.Close()
		if err != nil {
			log.Warnf(ctx, "关闭请求失败:%s", err.Error())
		}
	}(resp.Body)
	if err != nil {
		return ""
	}
	return resp.Request.URL.String()
}

// 多次绑定的情况处理
func CurrMoreBing(ctx *gin.Context, data interface{}) error {
	if ctx.ContentType() == "application/json" {
		return ctx.ShouldBindBodyWith(data, binding.JSON)
	}
	return ctx.Bind(data)
}

// 获取请求体的json参数
func GetBodyJsonParams(c *gin.Context) (map[string]any, error) {
	requestBody := map[string]any{}
	if err := CurrMoreBing(c, &requestBody); err != nil {
		return nil, err
	}
	return requestBody, nil
}

// 获取请求体的json参数
func GetUrlParams(c *gin.Context) (map[string]any, error) {
	requestBody := map[string]any{}
	queryParams := c.Request.URL.Query()
	// 遍历参数和值
	for key, values := range queryParams {
		for _, value := range values {
			// 在这里对参数和值进行操作
			requestBody[key] = value
		}
	}
	return requestBody, nil
}

// 获取一个url字符串的path部份,不含query部份
func GetUrlPath(urlStr string) string {
	u, err := url.Parse(urlStr)
	if err != nil {
		return ""
	}
	return u.Path
}

// 获取一个url字符串的path部份,含query部份
func GetUrlUri(urlStr string) string {
	u, err := url.Parse(urlStr)
	if err != nil {
		return ""
	}
	return u.RequestURI()
}

// url的格式必须是:https://www.baidu.com/xxxx/1.jpg
func GetUrlFile(urlStr string) string {
	u, err := url.Parse(urlStr)
	if err != nil {
		return ""
	}
	return gfile.Basename(u.Path)
}

// 拆分字符串为数组(回车符，一行为一个元素)
func SplitLine(str string) []string {
	if str == "" {
		return []string{}
	}
	return gstr.Split(str, "\n")
}
