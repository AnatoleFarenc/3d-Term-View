package rendu

import (
	"fmt"
	"math"
	"strings"
)

type column struct {
	cos, sin   float64
	correction float64
	dist       float64
	u          float64
}

func shade(c Color, dist float64) Color {
	k := 1 / (1 + dist*0.2)
	return Color{R: uint8(float64(c.R) * k), G: uint8(float64(c.G) * k), B: uint8(float64(c.B) * k)}
}

func draw_pixel(row, height int, focal float64, col column, c CamPos, tex Textures) Color {
	p := float64(row) + 0.5
	wall := focal / col.dist
	top := (float64(height) - wall) / 2

	if p >= top && p < top+wall {
		return shade(tex.Wall.at(col.u, (p-top)/wall), col.dist)
	}

	dist := focal / (2 * math.Abs(p-float64(height)/2))
	ray := dist / col.correction
	x := c.X + col.cos*ray
	y := c.Y + col.sin*ray

	if p < top {
		return shade(tex.Ceiling.at(x, y), dist)
	}
	return shade(tex.Floor.at(x, y), dist)
}

func Render(m Map, c CamPos, tex Textures, width, height int) string {
	columns := make([]column, width)
	fov := math.Pi / 3
	half := math.Tan(fov / 2)
	focal := float64(width) / 2 / half
	pixel_height := height * 2

	for i := range columns {
		screen_x := 2*(float64(i)+0.5)/float64(width) - 1
		cur_angle := c.Angle + math.Atan(screen_x*half)
		distance := Raycast(m, c, cur_angle)

		col := column{
			cos:        math.Cos(cur_angle),
			sin:        math.Sin(cur_angle),
			correction: math.Cos(cur_angle - c.Angle),
		}
		col.dist = distance * col.correction

		x := c.X + col.cos*distance
		y := c.Y + col.sin*distance
		if math.Abs(x-math.Round(x)) < math.Abs(y-math.Round(y)) {
			col.u = y
		} else {
			col.u = x
		}
		columns[i] = col
	}

	var b strings.Builder
	for row := 0; row < height; row++ {
		for _, col := range columns {
			up := draw_pixel(row*2, pixel_height, focal, col, c, tex)
			down := draw_pixel(row*2+1, pixel_height, focal, col, c, tex)
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀",
				up.R, up.G, up.B, down.R, down.G, down.B)
		}
		b.WriteString("\x1b[0m\n")
	}
	return b.String()
}
