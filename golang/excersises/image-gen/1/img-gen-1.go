package main

import (
	"image"
	"image/color"

	"math"

	"golang.org/x/tour/pic"
)

type Image struct {
	width  int
	height int
}

func CalcColor(x, y int, funcType string) uint8 {
	switch funcType {
	case "medium":
		return uint8((x + y) / 2)

	case "mult":
		return uint8(x * y)

	case "mult1":
		return uint8(float64(x) * math.Tan(float64(y)*(3.14/2)))

	case "pow":
		return uint8(x ^ y)

	default:
		return 0
	}
}

func (i Image) At(x, y int) color.Color {

	clr := CalcColor(x, y, "medium")

	return color.RGBA{clr, clr, 255, 255}
}

func (i Image) Bounds() image.Rectangle {
	return image.Rectangle{
		Min: image.Point{X: 0, Y: 0},
		Max: image.Point{X: i.width, Y: i.height},
	}
}

func (i Image) ColorModel() color.Model {
	return color.RGBAModel
}

func main() {
	m := Image{width: 100, height: 100}

	pic.ShowImage(m)
}
