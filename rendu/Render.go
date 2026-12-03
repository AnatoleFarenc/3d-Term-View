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
	wall       *Texture
}

func (cfg *Config) shade(c Color, dist float64) Color {
	k := 1 / (1 + dist*cfg.Shading)
	return Color{R: uint8(float64(c.R) * k), G: uint8(float64(c.G) * k), B: uint8(float64(c.B) * k)}
}

func (cfg *Config) draw_pixel(row, height int, focal float64, col column, c CamPos) Color {
	p := float64(row) + 0.5
	wall := focal / col.dist
	top := (float64(height) - wall) / 2

	if p >= top && p < top+wall {
		if col.wall == nil {
			return Color{}
		}
		return cfg.shade(col.wall.at(col.u, (p-top)/wall), col.dist)
	}

	dist := focal / (2 * math.Abs(p-float64(height)/2))
	ray := dist / col.correction
	x := c.X + col.cos*ray
	y := c.Y + col.sin*ray

	if p < top {
		return cfg.shade(cfg.ceiling.at(x, y), dist)
	}
	return cfg.shade(cfg.floor.at(x, y), dist)
}

func (cfg *Config) Render(m Map, c CamPos, width, height int) string {
	columns := make([]column, width)
	fov := cfg.FOV * math.Pi / 180
	half := math.Tan(fov / 2)
	focal := float64(width) / 2 / half
	pixel_height := height * 2

	for i := range columns {
		screen_x := 2*(float64(i)+0.5)/float64(width) - 1
		cur_angle := c.Angle + math.Atan(screen_x*half)
		distance, wall := cfg.raycast(m, c, cur_angle)

		col := column{
			wall:       wall,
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

	sprites := cfg.findSprites(m, c, focal, width, pixel_height)

	var b strings.Builder
	for row := 0; row < height; row++ {
		for x, col := range columns {
			up := cfg.draw_pixel(row*2, pixel_height, focal, col, c)
			if color, ok := cfg.spritePixel(x, row*2, col.dist, sprites); ok {
				up = color
			}
			down := cfg.draw_pixel(row*2+1, pixel_height, focal, col, c)
			if color, ok := cfg.spritePixel(x, row*2+1, col.dist, sprites); ok {
				down = color
			}
			fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%dm\x1b[48;2;%d;%d;%dm▀",
				up.R, up.G, up.B, down.R, down.G, down.B)
		}
		b.WriteString("\x1b[0m\n")
	}
	return b.String()
}
