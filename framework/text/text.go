package text

var (
	RabbitMqClientEmpty         = "rabbitMq客户端为空"
	RabbitMqConnFailed          = "rabbitmq连接失败"
	RabbitMqHeartFailed         = "连接Mq心跳失败"
	RabbitMqChannelEntityFailed = "实例化RabbitMq的Channel失败"
	MqSendMsgFailed             = "发送消息到Mq失败"
	MqConnPanic                 = "连接Mq发生了意外"
	MqDoneSuccessFlag           = "Success"
	MqDoneFailedFlag            = "Failed"
	MqDoneTimeOutFlag           = "TimeOut"
	MqHeartFlag                 = "heart"

	RedisRspNil = "redis: nil" // redis获取结果为空时的字符串值,请注意中间的空格

	ConsumerDoFailedConfigFailed  = "消费端业务执行失败，结果确认返回失败"
	ConsumerDoSuccessConfigFailed = "消费端业务执行成功，结果确认返回失败"
)
