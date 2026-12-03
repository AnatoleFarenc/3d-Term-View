package rendu

import (
	"math"
)

func Raycast(m Map, c CamPos, angle float64) float64 {
	const step = 0.01

	x, y := c.X, c.Y
	dx := math.Cos(angle) * step
	dy := math.Sin(angle) * step
	distance := 0.0

	for {
		x += dx
		y += dy
		distance += step

		if x < 0 || y < 0 || int(y) >= len(m) || int(x) >= len(m[int(y)]) {
			return distance
		}
		if m[int(y)][int(x)] == '#' {
			return distance
		}
	}
}
