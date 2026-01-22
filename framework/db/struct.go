package db

// 一些数据库结构体的公共方法,其它模块在使用时可以直接调用，以减少硬编码和map的使用
type TablePlugin struct {
	Id         uint        `gorm:"column:id;type:uint;primary_key;AUTO_INCREMENT" json:"id"`
	Title      string      `gorm:"column:title;type:varchar(100);uniqueIndex;comment:toolServer标题" json:"title" search:"true"`
	ExecPath   string      `gorm:"column:exec_path;type:varchar(100);comment:执行命令路径" json:"exec_path" search:"true"`
	Params     string      `gorm:"column:params;type:varchar(500);comment:执行命令时的参数" json:"params"  search:"true"`
	Version    string      `gorm:"column:version;type:varchar(50);comment:版本号" json:"version" search:"true"` // 如:1.0.1,物理机在下载的时候会根据版本号来判断是否需要下载，并下载最新版的内容
	Config     interface{} `gorm:"column:config;type:text;comment:配置json字符串" json:"config"`
	TaskType   string      `gorm:"column:task_type;type:varchar(1000);comment:任务类型" json:"task_type" search:"true"`
	Status     uint        `gorm:"column:status;type:tinyint;comment:是否启用" json:"status"`
	MerchantId int         `gorm:"column:merchant_id;type:int;comment:商户ID" json:"merchant_id"`
	UserId     uint        `gorm:"column:user_id;type:int;comment:开发者ID" json:"user_id"`
	CUD
}

type TableLogToolServiceTask struct {
	Id         uint   `gorm:"column:id;type:uint;primary_key;AUTO_INCREMENT;comment:自增主键" json:"id"`
	MerchantId uint   `gorm:"column:merchant_id;type:int;comment:渠道ID" json:"merchant_id"`
	ReqUserId  uint   `gorm:"column:req_user_id;type:int;comment:请求执行的用户ID" json:"req_user_id"`
	Context    string `gorm:"column:context;type:text;comment:日志内容" json:"context"`
	Ip         string `gorm:"column:ip;type:varchar(20);comment:物理服务器IP" json:"ip"`
	UserId     uint   `gorm:"column:user_id;type:int;comment:开发者ID" json:"user_id"`
	CUD
}
