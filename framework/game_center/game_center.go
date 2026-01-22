package game_center

type Config struct {
	Host      string `yaml:"Host"`
	StatusUrl string `yaml:"StatusUrl"`
	OpenUrl   string `yaml:"OpenUrl"`
	StopUrl   string `yaml:"StopUrl"`
	ExitUrl   string `yaml:"ExitUrl"`
}
