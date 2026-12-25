package analyzer

import (
	"image"
	"image/color"
	"math"

	"github.com/lucasb-eyer/go-colorful"

	"github.com/white66-7/imageor/internal/model"
)

func pixelHSV(img image.Image, x, y int) (h, s, v float64) {
	c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
	col := colorful.Color{
		R: float64(c.R) / 255,
		G: float64(c.G) / 255,
		B: float64(c.B) / 255,
	}
	return col.Hsv()
}

// ImageHSV 计算整图聚合 HSV
func ImageHSV(img image.Image) model.HSV {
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

	out := model.HSV{}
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
