package analyzer

import (
	"image"
	"image/color"
	"math"
	"sort"

	"github.com/disintegration/imaging"

	"github.com/white66-7/imageor/internal/model"
)

const (
	sampleSize    = 200  // 采样图最长边
	minChroma     = 0.04 // OKLab 色度低于此值视为无彩色
	minColorful   = 0.08 // 彩色面积低于此值视为黑白灰图
	hueWindow     = 30   // 一个色团覆盖峰值两侧的角度
	minShare      = 0.15 // 色团占比低于此值则忽略
	maxColors     = 3
	oliveMaxVal   = 0.70 // 黄色区间里明度低于此值的是橄榄绿
	bgAreaForName = 0.35 // 白/黑面积超过此值时写进名称
)

// AnalyzeTone 色调分析入口
func AnalyzeTone(img image.Image) model.ToneResult {
	// Box 滤波按面积平均，不会像 Lanczos 那样在边缘产生过冲
	small := imaging.Fit(img, sampleSize, sampleSize, imaging.Box)

	var hist, valHist [360]float64
	var total, colored, white, gray, black, sumS, sumV float64

	b := small.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := small.NRGBAAt(x, y)
			if c.A < 128 { // 忽略透明像素
				continue
			}
			total++
			h, s, v := pixelHSV(small, x, y)
			sumS += s
			sumV += v

			l, chroma := oklabLC(c)
			switch {
			case chroma >= minChroma && l > 0.2:
				colored++
				hist[int(h)%360] += chroma // 越鲜艳，票数越高
				valHist[int(h)%360] += chroma * v
			case l > 0.85:
				white++
			case l < 0.35:
				black++
			default:
				gray++
			}
		}
	}

	res := model.ToneResult{Palette: []model.ColorShare{}}
	if total == 0 {
		total = 1
	}
	res.AvgSat, res.AvgVal = sumS/total, sumV/total
	res.ColorfulArea = colored / total
	res.WhiteArea, res.GrayArea, res.BlackArea = white/total, gray/total, black/total
	res.Brightness = classifyBright(res.AvgVal)

	if res.ColorfulArea >= minColorful {
		res.Palette = findPeaks(hist, valHist)
	}

	if len(res.Palette) == 0 {
		res.IsNeutral = true
		res.HueCategory, res.HueCategoryCN = "gray", "灰"
		res.Temperature, res.TemperatureCN = "neutral", "中性"
		res.Tone, res.ToneName = "neutral", "黑白灰调"
		return res
	}

	main := res.Palette[0]
	res.Hue, res.HueCategory, res.HueCategoryCN = main.Hue, main.Category, main.CategoryCN
	res.Temperature, res.TemperatureCN = paletteTemp(res.Palette)
	res.Tone = res.Temperature + "-" + main.Category
	res.ToneName = toneName(res)
	return res
}

// oklabLC 返回 OKLab 的明度和色度，比 HSV 的 S 更接近人眼感受
func oklabLC(c color.NRGBA) (float64, float64) {
	lin := func(u uint8) float64 {
		v := float64(u) / 255
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	r, g, b := lin(c.R), lin(c.G), lin(c.B)
	l := math.Cbrt(0.4122214708*r + 0.5363325363*g + 0.0514459929*b)
	m := math.Cbrt(0.2119034982*r + 0.6806995451*g + 0.1073969566*b)
	s := math.Cbrt(0.0883024619*r + 0.2817188376*g + 0.6299787005*b)
	L := 0.2104542553*l + 0.7936177850*m - 0.0040720468*s
	A := 1.9779984951*l - 2.4285922050*m + 0.4505937099*s
	B := 0.0259040371*l + 0.7827717662*m - 0.8086757660*s
	return L, math.Hypot(A, B)
}

// findPeaks 在色相直方图上反复取最大的色团
func findPeaks(hist, valHist [360]float64) []model.ColorShare {
	var total float64
	for _, w := range hist {
		total += w
	}

	var out []model.ColorShare
	for total > 0 && len(out) < maxColors {
		// 滑动窗口找权重最集中的位置（三角权重，首尾相接）
		best, bestScore := 0, 0.0
		for center := 0; center < 360; center++ {
			score := 0.0
			for d := -hueWindow; d <= hueWindow; d++ {
				score += hist[(center+d+360)%360] * float64(hueWindow+1-abs(d))
			}
			if score > bestScore {
				best, bestScore = center, score
			}
		}

		// 只在色团内部求圆周平均，然后把它从直方图中移除
		var sin, cos, val, weight float64
		for d := -hueWindow; d <= hueWindow; d++ {
			i := (best + d + 360) % 360
			rad := float64(i) * math.Pi / 180
			sin += math.Sin(rad) * hist[i]
			cos += math.Cos(rad) * hist[i]
			weight += hist[i]
			val += valHist[i]
			hist[i] = 0
		}
		if weight == 0 {
			break
		}
		if weight/total < minShare {
			continue
		}
		h := math.Mod(math.Atan2(sin, cos)*180/math.Pi+360, 360)
		cat, cn := classifyHue(h)
		// 暗黄色在人眼里是橄榄绿（松针、树叶）
		if cat == "yellow" && val/weight < oliveMaxVal {
			cat, cn = "green", "绿"
		}
		out = append(out, model.ColorShare{Hue: h, Category: cat, CategoryCN: cn, Share: weight / total})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Share > out[j].Share })
	return out
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// paletteTemp 按各色团比重投票决定冷暖
func paletteTemp(p []model.ColorShare) (string, string) {
	var warm, cool, sum float64
	for _, c := range p {
		sum += c.Share
		switch t, _ := classifyTemp(c.Category); t {
		case "warm":
			warm += c.Share
		case "cool":
			cool += c.Share
		}
	}
	switch {
	case warm-cool > 0.2*sum:
		return "warm", "暖"
	case cool-warm > 0.2*sum:
		return "cool", "冷"
	default:
		return "neutral", "中性"
	}
}

func toneName(r model.ToneResult) string {
	prefix := ""
	switch {
	case r.WhiteArea >= bgAreaForName:
		prefix = "白底"
	case r.BlackArea >= bgAreaForName:
		prefix = "黑底"
	case r.Brightness == "dark":
		prefix = "暗"
	case r.Brightness == "light":
		prefix = "亮"
	}
	colors := r.Palette[0].CategoryCN
	if len(r.Palette) > 1 && r.Palette[1].Category != r.Palette[0].Category {
		colors += r.Palette[1].CategoryCN
	}
	return prefix + colors + r.TemperatureCN + "色调"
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
