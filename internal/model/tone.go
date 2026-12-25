package model

type HSV struct {
	H float64 `json:"h"`
	S float64 `json:"s"`
	V float64 `json:"v"`
}

type ToneResult struct {
	Hue           float64 `json:"hue"`
	AvgSat        float64 `json:"avgSat"`
	AvgVal        float64 `json:"avgVal"`
	HueCategory   string  `json:"hueCategory"`
	HueCategoryCN string  `json:"hueCategoryCN"`
	Brightness    string  `json:"brightness"`
	Temperature   string  `json:"temperature"`
	TemperatureCN string  `json:"temperatureCN"`
	Tone          string  `json:"tone"`
	ToneName      string  `json:"toneName"`
	IsNeutral     bool    `json:"isNeutral"`
}
