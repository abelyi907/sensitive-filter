package db

type Config struct {
	Host string `yaml:"Host"`
	Name string `yaml:"Name"`
	User string `yaml:"User"`
	Pass string `yaml:"Pass"`
	Port int    `yaml:"Port"`
}
