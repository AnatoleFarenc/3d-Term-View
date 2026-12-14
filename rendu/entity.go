package rendu

import "math"

// Entity is a sprite with a free position, unlike the sprites of the map tiles.
type Entity struct {
	Sprite string  `json:"sprite"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Height float64 `json:"height"`
	// Radius is half the side of the square that the entity blocks.
	Radius float64 `json:"radius"`
	// To is the other end of the patrol, which starts at X, Y. Speed is in cells per second.
	To    *Point  `json:"to"`
	Speed float64 `json:"speed"`

	tex       *Texture
	start     Point
	returning bool
}

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Entities map[string]*Entity

// Covers tells whether the point is closer than the radius plus margin to the entity.
func (e *Entity) Covers(x, y, margin float64) bool {
	reach := e.Radius + margin
	return math.Abs(x-e.X) < reach && math.Abs(y-e.Y) < reach
}

// Blocks tells whether one of the entities covers the point.
func (entities Entities) Blocks(x, y float64) bool {
	for _, e := range entities {
		if e.Covers(x, y, 0) {
			return true
		}
	}
	return false
}

// MoveEntity places the entity at x, y, unless the map does not allow it.
func (cfg *Config) MoveEntity(m Map, e *Entity, x, y float64) bool {
	if !cfg.Walkable(m, x, y) {
		return false
	}
	e.X, e.Y = x, y
	return true
}

// NextPatrolStep returns where the entity should be after the given number of
// seconds. It turns back when it has reached one end of its patrol.
func (e *Entity) NextPatrolStep(seconds float64) (float64, float64) {
	if e.To == nil {
		return e.X, e.Y
	}
	target := *e.To
	if e.returning {
		target = e.start
	}
	dx, dy := target.X-e.X, target.Y-e.Y
	dist := math.Hypot(dx, dy)
	step := e.Speed * seconds
	if dist <= step {
		e.returning = !e.returning
		return target.X, target.Y
	}
	return e.X + dx/dist*step, e.Y + dy/dist*step
}
