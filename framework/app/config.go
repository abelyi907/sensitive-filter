package app

type Config struct {
	GinMode      string   `yaml:"GinMode"`      // GIN框架的运行模式，可选值："debug", "release"
	Port         string   `yaml:"Port"`         // 监听端口
	CorsDomain   []string `yaml:"CorsDomain"`   // 跨域白名单
	ReadTimeout  uint     `yaml:"ReadTimeout"`  // 读超时（秒）
	WriteTimeout uint     `yaml:"WriteTimeout"` // 写超时（秒）
	CertFiles    []string `yaml:"CertFiles"`    // HTTPS 证书文件
	KeyFiles     []string `yaml:"KeyFiles"`     // HTTPS 私钥文件
	SignMd5Salt  string   `yaml:"SignMd5Salt"`  // 服务器通信签名密钥
	Debug        bool     `yaml:"Debug"`        // 是否开启调试模式
	PluginPath   string   `yaml:"PluginPath"`   // 测试插件路径,当debug为true时有效
	PluginParam  string   `yaml:"PluginParam"`  // 测试插件参数，当debug为true时有效
	Domain       string   `yaml:"Domain"`       // 域名地址
	ShortUrlPath string   `yaml:"ShortUrlPath"` // 短链接路由
	MerchantId   uint     `yaml:"MerchantId"`   // 商户ID
	ApiHost      string   `yaml:"ApiHost"`      // API Host地址
	MicroEndUrl  string   `yaml:"MicroEndUrl"`  // 微端地址
	IsPkgMachine bool     `yaml:"IsPkgMachine"` // 是否是打包机器
	TempFilePath string   `yaml:"TempFilePath"` // 临时生成文件存放的目录，一段时间后可以清理掉
	RunProcName  string   `yaml:"RunProcName"`  // 运行进程名称
}
