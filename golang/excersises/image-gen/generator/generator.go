package generator

import (
	"math"
)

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

func Pic(dx, dy int) [][]uint8 {
	funcType := "mult1"
	result := make([][]uint8, dy)

	/**/
	for y := 0; y < dy; y++ {
		result[y] = make([]uint8, dx)

		for x := 0; x < dx; x++ {
			result[y][x] = CalcColor(x, y, funcType)
		}
	}
	/**/

	return result
}
