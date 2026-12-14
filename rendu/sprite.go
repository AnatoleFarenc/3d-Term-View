package rendu

import (
	"math"
	"slices"
)

const nearLimit = 0.2

type sprite struct {
	tex                      *Texture
	dist                     float64
	left, top, width, height float64
}

func (cfg *Config) findSprites(m Map, c CamPos, focal float64, width, height int) []sprite {
	var sprites []sprite
	cos, sin := math.Cos(c.Angle), math.Sin(c.Angle)

	add := func(tex *Texture, x, y, size float64) {
		ox, oy := x-c.X, y-c.Y
		front := ox*cos + oy*sin
		side := -ox*sin + oy*cos
		if front < nearLimit {
			return
		}

		s := sprite{tex: tex, dist: front}
		s.height = size * focal / front
		s.width = s.height * tex.ratio()
		s.left = float64(width)/2 + side*focal/front - s.width/2
		floor := float64(height)/2 + 0.5*focal/front
		s.top = floor - s.height
		sprites = append(sprites, s)
	}

	for row, line := range m {
		for col, cell := range line {
			def := cfg.tiles[byte(cell)]
			if def.sprite != nil {
				add(def.sprite, float64(col)+0.5, float64(row)+0.5, def.height)
			}
		}
	}
	for _, e := range cfg.Entities {
		add(e.tex, e.X, e.Y, e.Height)
	}

	slices.SortFunc(sprites, func(a, b sprite) int {
		switch {
		case a.dist < b.dist:
			return -1
		case a.dist > b.dist:
			return 1
		}
		return 0
	})
	return sprites
}

func (cfg *Config) spritePixel(x, row int, wallDist float64, sprites []sprite) (Color, bool) {
	for _, s := range sprites {
		if s.dist >= wallDist {
			break
		}
		u := (float64(x) + 0.5 - s.left) / s.width
		v := (float64(row) + 0.5 - s.top) / s.height
		if u < 0 || u >= 1 || v < 0 || v >= 1 {
			continue
		}
		if color, visible := s.tex.pixel(u, v); visible {
			return cfg.shade(color, s.dist), true
		}
	}
	return Color{}, false
}
