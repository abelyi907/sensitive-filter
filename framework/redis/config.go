package redis

type Config struct {
	Host               string `yaml:"Host"`
	Port               int    `yaml:"Port"`
	Name               int    `yaml:"Name"`
	Pass               string `yaml:"Pass"`
	TrusteeshipVersion uint   `yaml:"TrusteeshipVersion"`
}
