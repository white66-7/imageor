package model

type HSV struct {
	H float64 `json:"h"`
	S float64 `json:"s"`
	V float64 `json:"v"`
}

// ColorShare 表示画面中的一种主要颜色
type ColorShare struct {
	Hue        float64 `json:"hue"`
	Category   string  `json:"category"`
	CategoryCN string  `json:"categoryCN"`
	Share      float64 `json:"share"` // 占彩色部分的比重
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

	Palette      []ColorShare `json:"palette"`
	ColorfulArea float64      `json:"colorfulArea"` // 彩色像素面积占比
	WhiteArea    float64      `json:"whiteArea"`
	GrayArea     float64      `json:"grayArea"`
	BlackArea    float64      `json:"blackArea"`
}
