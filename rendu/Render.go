package rendu

import (
	"fmt"
	"math"
	"strings"
)

func draw_pixel(row, wall, height int, dist float64) Color {
	top := (height - wall) / 2
	if row < top {
		return Color{R: 40, G: 40, B: 80}
	}
	if row < top+wall {
		shade := 1 / (1 + dist*0.2)
		red := uint8(170 * shade)
		green := uint8(80 * shade)
		blue := uint8(80 * shade)
		return Color{R: red, G: green, B: blue}
	}
	return Color{R: 70, G: 70, B: 70}
}

func Render(m Map, c CamPos, width, height int) string {
	walls := make([]int, width)
	dist := make([]float64, width)
	fov := math.Pi / 3
	start_fov := c.Angle - fov/2
	pixel_height := height * 2

	for col := 0; col < width; col++ {
		cur_angle := start_fov + fov*float64(col)/float64(width)
		distance := Raycast(m, c, cur_angle)
		dist[col] = distance * math.Cos(cur_angle-c.Angle)
		walls[col] = min(int(float64(pixel_height)/dist[col]), pixel_height)
	}

	var b strings.Builder
	for row := 0; row < height; row++ {
		for col := 0; col < width; col++ {
			up := draw_pixel(row*2, walls[col], pixel_height, dist[col])
			down := draw_pixel(row*2+1, walls[col], pixel_height, dist[col])
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀",
				up.R, up.G, up.B, down.R, down.G, down.B)
		}
		b.WriteString("\x1b[0m\n")
	}
	return b.String()
}
