package utils

import (
	"Server/common"
	"Server/framework/log"
	"bytes"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"runtime/pprof"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/gogf/gf/v2/container/garray"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/gogf/gf/v2/text/gregex"
	"github.com/gogf/gf/v2/text/gstr"
	"github.com/gogf/gf/v2/util/gconv"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// 对字符串设置默认值
func DefaultString(originValue, defaultValue string) string {
	if originValue == "" {
		return defaultValue
	}
	return originValue
}

// 对bool设置默认值,bool本身为false,可以设为true
func DefaultBool(originValue, defaultValue bool) bool {
	if !originValue {
		return defaultValue
	}
	return originValue
}

func Println(param ...any) {
	if !GetEnvBool("App.Debug") {
		return
	}
	rsp := garray.NewArrayFrom(param)
	_ = rsp.InsertBefore(0, gtime.Now().Format("Y-m-d H:i:s.u "))
	fmt.Println(rsp.Interfaces()...)
}

func CreateIdFlagForUser(ctx *gin.Context, userType, user any) string {
	wsUser := gconv.String(userType) + "_" + gconv.String(user)
	ctx.Set(common.WsUser, wsUser)
	return wsUser
}

// 判断一个元素是否在数组中
func InStringArray(origin string, target []string) bool {
	for _, v := range target {
		if v == origin {
			return true
		}
	}
	return false
}

// 以current的结构为准，以origin的值为准,把origin的值合并到current中，
// 注意:如果某key在current和origin中都存在，那么current中对应的值为origin中的值
// 如果某key在current中存在，origin不存在，则默认为current中的值.
// 支持多级map
func SupplementJson(origin, current map[string]interface{}) map[string]interface{} {
	for k := range current {
		// 原map中key存在
		if _, ok := origin[k]; ok {
			// 当前key ,现和原都是map
			if vc2, flag2 := current[k].(map[string]any); flag2 {
				if vm, flag := origin[k].(map[string]any); flag {
					current[k] = SupplementJson(vm, vc2)
				}
			} else {
				current[k] = origin[k]
			}
		}
	}

	return current
}

// 只有当origin里的key存在时，才把其值赋给target
func SetMapIfKeyExist(target, origin map[string]any, key string) map[string]any {
	if v, ok := origin[key]; ok {
		target[key] = v
	}

	return target
}

// 格式化路径，
// 1. 最后位去掉反斜杠和斜杠
func FormatPath(path string) string {
	path, _ = gregex.ReplaceString(`\\{1,}$`, "", path)
	path, _ = gregex.ReplaceString(`/{1,}$`, "", path)

	return path
}

// 通过tool server的ID，生成对应需要监听的queue name
func GetQueueNameByEcs(flag string) string {
	return "tool_server_pull_" + flag
}

func GetProxyToolQueueName(ip string) string {
	return common.RedisMqMsg + ":" + GetQueueNameByEcs(ip)
}

func GetLocalIP() string {
	conn, _ := net.Dial("udp", "8.8.8.8:80")
	defer func(conn net.Conn) {
		_ = conn.Close()
	}(conn)
	localAddress := conn.LocalAddr().(*net.UDPAddr)
	return gconv.String(localAddress.IP)
}

func Recover(ctx *gin.Context, msg ...string) {
	if err := recover(); err != nil {
		msgStr := ""
		if len(msg) > 1 {
			msgStr = fmt.Sprintf(msg[0], gconv.Interfaces(msg[1:])...)
		} else if len(msg) == 1 {
			msgStr = msg[0]
		}
		_ = log.Error(ctx, errors.New("应用崩溃."), common.PanicError+msgStr+gconv.String(err))
	}
}

func RecoverCli(dns string) {
	if err := recover(); err != nil {
		_ = log.Error(nil, errors.New("应用崩溃!"), common.PanicError+gconv.String(err))
		return
	}
	// if err := sentry.Init(sentry.ClientOptions{
	// 	Dsn:              dns,
	// 	EnableTracing:    true,
	// 	TracesSampleRate: 1.0,
	// }); err != nil {
	// 	fmt.Printf("Sentry initialization failed: %v\n", err)
	// }
}

// 返回结构松标签中的msg
func GetValidMsg(err error, obj any) string {
	if err == nil {
		return ""
	}
	// 使用的时候，需要传obj的指针
	getObj := reflect.TypeOf(obj)
	// 将err接口断言为具体类型
	var errs validator.ValidationErrors
	if errors.As(err, &errs) {
		// 断言成功
		for _, e := range errs {
			// 根据报错字段名，获取结构体的提示信息
			return getTypeMsg(e, getObj)
		}
	}

	return err.Error()
}

func getTypeMsg(err validator.FieldError, obj reflect.Type) string {
	ef := err.StructNamespace()
	efArr := gstr.Split(ef, ".")
	if len(efArr) == 1 {
		return "验证错误"
	}
	newObj, _ := obj.Elem().FieldByName(efArr[1])
	for i := 2; i < len(efArr); i++ {
		newObj, _ = newObj.Type.FieldByName(efArr[i])
	}
	msg := newObj.Tag.Get("msg")
	return msg

}

func IsValidIP(ip string) bool {
	regex := `^(\d{1,3}\.){3}\d{1,3}$`
	pattern := regexp.MustCompile(regex)

	return pattern.MatchString(ip)
}

// 采集pprof的cpu信息到文件中
func GetPProfCPU(filePath string) {
	w, _ := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	_ = pprof.StartCPUProfile(w)
	go func() {
		time.Sleep(120 * time.Second)
		pprof.StopCPUProfile()
	}()
}

// 采集pprof的内存信息到文件中
func GetPProfHeap(filePath string) {
	go func() {
		w, _ := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
		_ = pprof.WriteHeapProfile(w)
		c := make(chan int)
		<-c
	}()

}

func If[T any](cond bool, trueVal any, falseVal any) any {
	if cond {
		return trueVal
	}
	return falseVal
}

// gbk转utf8编码
func GbkToUtf8(gbkData string) (string, error) {
	reader := transform.NewReader(bytes.NewReader([]byte(gbkData)), simplifiedchinese.GBK.NewDecoder())
	utf8Data, err := io.ReadAll(reader)
	if err != nil {
		return "", err
	}
	return string(utf8Data), nil
}

func UTF8ToGBK2(s string) string {
	// 将字符串转换为[]byte
	src := []byte(s)
	// 创建GBK编码器
	encoder := simplifiedchinese.GBK.NewEncoder()
	// 使用transform将UTF-8转换为GBK
	dst, _, err := transform.Bytes(encoder, src)
	if err != nil {
		return ""
	}
	return string(dst)
}

// 删除数组或切片中的元素
func DelArrayElement(arr []any, index int) []any {
	if index < 0 || index >= len(arr) {
		return arr
	}
	if index == len(arr)-1 {
		return arr[:index]
	}
	if index == 0 {
		return arr[1:]
	}
	return append(arr[:index], arr[index+1:]...)
}

// 当是windows系统时，返回格式化后的路径
func CdPath(path string) string {
	switch runtime.GOOS {
	case "darwin":
	case "windows":
		{
			area := RegexKuoHao(path, `([a-zA-z]\:)`)
			return fmt.Sprintf("%s && %s", area, path)
		}

	}
	return path
}

// 字符串格式化返回值
func FormatRsp(data string) any {
	if data == "" {
		return ""
	}
	first := data[0]
	last := data[len(data)-1]
	if first == '{' && last == '}' {
		return gconv.Map(data)
	}
	if first == '[' && last == ']' {
		return gconv.SliceAny(data)
	}
	return data
}

func IfString(cond bool, trueVal string, falseVal string) string {
	if cond {
		return trueVal
	}
	return falseVal
}
func IfInt(cond bool, trueVal int, falseVal int) int {
	if cond {
		return trueVal
	}
	return falseVal
}
func IfUint(cond bool, trueVal uint, falseVal uint) uint {
	if cond {
		return trueVal
	}
	return falseVal
}
func IfInt64(cond bool, trueVal int64, falseVal int64) int64 {
	if cond {
		return trueVal
	}
	return falseVal
}

// 把字符串分割为字符串数组
func SplitString(str string, sep string) []string {
	return gstr.Split(str, sep)
}

// 如果字符串中有字时间值，则不添加，若没有，侧添加
func AddTimeStrStr(str string) string {
	flag := gregex.IsMatchString(`^\d{4}-\d{1,2}-\d{1,2} \d{1,2}:\d{1,2}:\d{1,2}`, str)
	if flag {
		return str
	} else {
		return gtime.Now().Format("Y-m-d H:i:s ") + str
	}
}

// 获取版本号,格式如下:11.22.33.44, 最后返回44,失败返回0
func GetMkCodeVersion(str string) uint {
	if str == "" {
		return 0
	}
	arr := gstr.Split(str, ".")
	if len(arr) > 3 {
		return gconv.Uint(arr[3])
	}
	return 0
}

// 对每个平台账号进行格式化后返回
func FormatUserPlatformToAccount(platform, account string) string {
	if strings.ToLower(platform) == strings.ToLower(common.PlatformNameMk) || platform == "" {
		return account
	}

	return platform + common.AccountPlatformSeparator + account
}

// 对某方法进行重试
/**
调用示例:
*
err := Retry(2, 1*time.Second, func() error {
		return getUrl("这是一个提示参数") // 在此处传递参数
	})
*/
func Retry(attempts int, sleep time.Duration, fn func() error) error {
	if err := fn(); err != nil {
		if attempts--; attempts > 0 {
			time.Sleep(sleep)
			return Retry(attempts, 2*sleep, fn) // 指数退避
		}
		return err
	}
	return nil
}

// 获取map中的值,并转为string
func GetMapValueString(m map[string]any, key string) string {
	if v, ok := m[key]; ok {
		return gconv.String(v)
	}
	return ""
}

// 获取禁止登陆的key
func BanLoginKey(uid uint) string {
	return common.UserTempBanLogin + ":" + gconv.String(uid)
}

// 删除字符串中的html代码，只保留内容
func DelHtml(str string) string {
	re, _ := regexp.Compile("\\<[\\S\\s]+?\\>")
	str = re.ReplaceAllString(str, "")
	return str
}
