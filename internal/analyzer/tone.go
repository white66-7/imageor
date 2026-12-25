package analyzer

import (
	"image"

	"github.com/nfnt/resize"

	"github.com/white66-7/imageor/internal/model"
)

// 色调分析入口
func AnalyzeTone(img image.Image) model.ToneResult {
	small := resize.Resize(50, 0, img, resize.Lanczos3)
	hsv := ImageHSV(small)

	res := model.ToneResult{
		Hue:    hsv.H,
		AvgSat: hsv.S,
		AvgVal: hsv.V,
	}

	// 无彩色
	if hsv.S < 0.10 {
		res.IsNeutral = true
		res.HueCategory = "gray"
		res.HueCategoryCN = "灰"
		res.Temperature = "neutral"
		res.TemperatureCN = "中性"
		res.Brightness = classifyBright(hsv.V)
		res.Tone = "neutral"
		res.ToneName = "黑白灰调"
		return res
	}

	res.HueCategory, res.HueCategoryCN = classifyHue(hsv.H)
	res.Brightness = classifyBright(hsv.V)
	res.Temperature, res.TemperatureCN = classifyTemp(res.HueCategory)
	res.Tone, res.ToneName = deriveTone(
		res.HueCategory, res.HueCategoryCN,
		res.Temperature, res.TemperatureCN,
		res.Brightness, false,
	)
	return res
}

func classifyHue(h float64) (string, string) {
	switch {
	case h < 15 || h >= 345:
		return "red", "红"
	case h < 45:
		return "orange", "橙"
	case h < 70:
		return "yellow", "黄"
	case h < 160:
		return "green", "绿"
	case h < 195:
		return "cyan", "青"
	case h < 255:
		return "blue", "蓝"
	case h < 290:
		return "purple", "紫"
	default:
		return "pink", "粉"
	}
}

func classifyTemp(hueCategory string) (string, string) {
	switch hueCategory {
	case "red", "orange", "yellow", "pink":
		return "warm", "暖"
	case "cyan", "blue", "purple":
		return "cool", "冷"
	default:
		return "neutral", "中性"
	}
}

func classifyBright(avgVal float64) string {
	switch {
	case avgVal < 0.35:
		return "dark"
	case avgVal < 0.70:
		return "mid"
	default:
		return "light"
	}
}

func deriveTone(hueCat, hueCatCN, temp, tempCN, bright string, isNeutral bool) (string, string) {
	if isNeutral {
		return "neutral", "黑白灰调"
	}

	brightCN := ""
	switch bright {
	case "dark":
		brightCN = "暗"
	case "light":
		brightCN = "亮"
	}

	toneName := brightCN + tempCN + hueCatCN + "色调"
	tone := temp + "-" + hueCat
	return tone, toneName
}
