package log

type Config struct {
	LogPath string `yaml:"LogPath"` // 业务日志文件保存路径
	AccPath string `yaml:"AccPath"` // 访问日志文件保存路径
	SqlPath string `yaml:"SqlPath"` // 数据库日志文件保存路径
	Level   string `yaml:"Level"`   // 日志等级
	Count   uint   `yaml:"Count"`   // 日志文件最多保存数量
}
