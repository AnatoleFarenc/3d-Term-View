package rendu

import (
	"math"
)

func (cfg *Config) raycast(m Map, c CamPos, angle float64) (float64, *Texture) {
	dirX := math.Cos(angle)
	dirY := math.Sin(angle)

	mapX, mapY := int(c.X), int(c.Y)

	deltaX := math.Abs(1 / dirX)
	deltaY := math.Abs(1 / dirY)

	stepX, sideX := 1, (float64(mapX)+1-c.X)*deltaX
	if dirX < 0 {
		stepX, sideX = -1, (c.X-float64(mapX))*deltaX
	}
	stepY, sideY := 1, (float64(mapY)+1-c.Y)*deltaY
	if dirY < 0 {
		stepY, sideY = -1, (c.Y-float64(mapY))*deltaY
	}

	for {
		var distance float64

		if sideX < sideY {
			distance = sideX
			sideX += deltaX
			mapX += stepX
		} else {
			distance = sideY
			sideY += deltaY
			mapY += stepY
		}

		if mapX < 0 || mapY < 0 || mapY >= len(m) || mapX >= len(m[mapY]) {
			return distance, nil
		}
		if wall := cfg.tiles[m[mapY][mapX]].wall; wall != nil {
			return distance, wall
		}
	}
}
