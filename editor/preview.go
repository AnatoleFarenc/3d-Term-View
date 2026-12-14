package main

import (
	"math"
	"strings"
	"time"
)

const (
	tick       = 100 * time.Millisecond
	bodyRadius = 0.2
)

// preview walks in the scene as it is now, saved or not.
func (a *app) preview(s *Scene) error {
	cfg, m, err := s.load()
	if err != nil {
		return err
	}
	cam := cfg.Camera.CamPos()
	rows, cols := a.term.size()
	width, height := cols, rows-1 // the whole terminal
	if width < 1 || height < 1 {
		return nil
	}
	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	for {
		frame := strings.TrimRight(cfg.Render(m, cam, width, height), "\n")
		a.term.draw(append(strings.Split(frame, "\n"), "Aperçu — flèches : bouger   q : revenir à l'éditeur"))

		select {
		case <-ticker.C:
			for _, e := range cfg.Entities {
				x, y := e.NextPatrolStep(tick.Seconds())
				next := *e
				next.X, next.Y = x, y
				if !next.Covers(cam.X, cam.Y, bodyRadius) {
					cfg.MoveEntity(m, e, x, y)
				}
			}
		case key, open := <-a.term.keys:
			step := 0.0
			switch key {
			case "up":
				step = cfg.Movement.Step
			case "down":
				step = -cfg.Movement.Step
			case "left":
				cam.Angle -= cfg.Movement.Turn * math.Pi / 180
			case "right":
				cam.Angle += cfg.Movement.Turn * math.Pi / 180
			case "q", "esc", "ctrl-c":
				return nil
			}
			if !open {
				return nil
			}
			if step != 0 {
				dx, dy := math.Cos(cam.Angle), math.Sin(cam.Angle)
				margin := math.Copysign(bodyRadius, step)
				if x := cam.X + dx*(step+margin); cfg.Walkable(m, x, cam.Y) && !cfg.Entities.Blocks(x, cam.Y) {
					cam.X += dx * step
				}
				if y := cam.Y + dy*(step+margin); cfg.Walkable(m, cam.X, y) && !cfg.Entities.Blocks(cam.X, y) {
					cam.Y += dy * step
				}
			}
		}
	}
}
