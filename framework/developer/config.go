package developer

type Config struct {
	SpecialAccount        string `yaml:"SpecialAccount"`
	MaxCreateOpenPlan     int    `yaml:"MaxCreateOpenPlan"`
	MaxCreateEdition      int    `yaml:"MaxCreateEdition"`
	MayManagePassportUser []uint `yaml:"MayManagePassportUser"`
}
