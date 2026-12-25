package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"

	"github.com/disintegration/imaging"
	"github.com/lucasb-eyer/go-colorful"
	"github.com/nfnt/resize"
)

// 原料
type HSV struct {
	H float64 `json:"h"` // 0~360 色相
	S float64 `json:"s"` // 0~1   饱和度
	V float64 `json:"v"` // 0~1   明度
}

type ToneResult struct {
	// 原始数据
	Hue    float64 `json:"hue"`
	AvgSat float64 `json:"avgSat"`
	AvgVal float64 `json:"avgVal"`

	// 一阶
	HueCategory   string `json:"hueCategory"`   // "blue" / "orange" / "yellow"
	HueCategoryCN string `json:"hueCategoryCN"` // "蓝" / "橙" / "黄"
	Brightness    string `json:"brightness"`    // "dark" / "mid" / "light"

	// 二阶
	Temperature   string `json:"temperature"`   // "cool" / "warm" / "neutral"
	TemperatureCN string `json:"temperatureCN"` // "冷" / "暖" / "中性"

	// 三阶
	Tone      string `json:"tone"`      // "cool-blue" / "warm-orange" / "neutral"
	ToneName  string `json:"toneName"`  // "冷蓝色调" / "暖橙色调" / "亮暖黄色调"
	IsNeutral bool   `json:"isNeutral"` // 是否黑白灰
}

// 逐像素
func pixelHSV(img image.Image, x, y int) (h, s, v float64) {
	c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	col := colorful.Color{
		R: float64(c.R) / 255,
		G: float64(c.G) / 255,
		B: float64(c.B) / 255,
	}
	return col.Hsv()
}

// 整图聚合 HSV

func imageHSV(img image.Image) HSV {
	bounds := img.Bounds()
	var sumCos, sumSin, totalW, sumS, sumV float64
	var n int

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			h, s, v := pixelHSV(img, x, y)
			sumS += s
			sumV += v
			n++

			w := s
			if w < 0.05 {
				continue
			}
			rad := h * math.Pi / 180
			sumCos += math.Cos(rad) * w
			sumSin += math.Sin(rad) * w
			totalW += w
		}
	}

	out := HSV{}
	if n > 0 {
		out.S = sumS / float64(n)
		out.V = sumV / float64(n)
	}
	if totalW > 0 {
		h := math.Atan2(sumSin, sumCos) * 180 / math.Pi
		if h < 0 {
			h += 360
		}
		out.H = h
	}
	return out
}

// 派生分类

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
	default: // green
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

// 明暗 + 色温 + 色相 + "色调"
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
	case "mid":
		brightCN = "" // 中等亮度不加前缀
	}

	toneName := brightCN + tempCN + hueCatCN + "色调"
	tone := temp + "-" + hueCat
	return tone, toneName
}

//  汇总成 ToneResult

func analyzeTone(img image.Image) ToneResult {
	hsv := imageHSV(img)

	res := ToneResult{
		Hue:    hsv.H,
		AvgSat: hsv.S,
		AvgVal: hsv.V,
	}

	// 无彩色判定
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

// main

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法：go run main.go <图片路径>")
		os.Exit(1)
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()

	img, err := imaging.Decode(f)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	small := resize.Resize(50, 0, img, resize.Lanczos3)

	res := analyzeTone(small)
	out, _ := json.MarshalIndent(res, "", "  ")
	fmt.Println(string(out))
}
