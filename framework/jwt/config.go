package jwt

type Config struct {
	Expire      int    `yaml:"Expire"`      // 过期时间，秒
	ReferExpire int    `yaml:"ReferExpire"` // 刷新时间，秒
	Secret      string `yaml:"Secret"`
	Issuer      string `yaml:"Issuer"`
}
