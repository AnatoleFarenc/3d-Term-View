package rendu

import (
	"math"
	"strings"
)

func Render(m Map, c CamPos, width, height int) string {
	walls := make([]int, width)
	fov := math.Pi / 3
	start_fov := c.Angle - fov/2

	for col := 0; col < width; col++ {
		cur_angle := start_fov + fov*float64(col)/float64(width)
		distance := Raycast(m, c, cur_angle)
		r := distance * math.Cos(cur_angle-c.Angle)
		walls[col] = min(int(float64(height)/r), height)
	}

	var b strings.Builder
	for row := 0; row < height; row++ {
		for col := 0; col < width; col++ {
			top := (height - walls[col]) / 2
			if row >= top && row < top+walls[col] {
				b.WriteByte('#')
			} else {
				b.WriteByte(' ')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}
