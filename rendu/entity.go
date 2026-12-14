package rendu

import (
	"fmt"
	"math"
)

// Entity is a sprite with a free position, unlike the sprites of the map tiles.
type Entity struct {
	Sprite string  `json:"sprite"`
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Height float64 `json:"height"`
	// Radius is half the side of the square that the entity blocks.
	Radius float64 `json:"radius"`
	// To is the other end of the patrol, which starts at X, Y. Speed is in cells per second.
	To    *Point  `json:"to,omitempty"`
	Speed float64 `json:"speed,omitempty"`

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

// AddEntity adds a copy of the entity to cfg.Entities, where it starts at its X, Y.
// The name must not be taken. The position is not checked against the map.
// To remove an entity, use delete(cfg.Entities, name).
func (cfg *Config) AddEntity(name string, e Entity) error {
	if _, taken := cfg.Entities[name]; taken {
		return fmt.Errorf("entity %q: already exists", name)
	}
	if err := cfg.prepare(&e); err != nil {
		return fmt.Errorf("entity %q: %w", name, err)
	}
	cfg.Entities[name] = &e
	return nil
}

// prepare checks an entity and sets what Render and the patrol need.
func (cfg *Config) prepare(e *Entity) error {
	if e.Height <= 0 {
		return fmt.Errorf("needs a positive height")
	}
	if e.Radius < 0 || e.Speed < 0 {
		return fmt.Errorf("radius and speed must not be negative")
	}
	tex, err := cfg.texture(e.Sprite)
	if err != nil {
		return err
	}
	e.tex = tex
	e.start = Point{X: e.X, Y: e.Y}
	e.returning = false
	return nil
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
