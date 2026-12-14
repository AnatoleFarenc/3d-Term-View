package main

import (
	"bufio"
	"fmt"
	"github.com/AnatoleFarenc/3d-Term-View/rendu"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	defaultConfig = "config.json"
	bodyRadius    = 0.2
	tick          = 100 * time.Millisecond
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	path := defaultConfig
	if len(os.Args) > 1 {
		path = os.Args[1]
	}

	cfg, err := rendu.LoadConfig(path)
	if err != nil {
		return err
	}
	m, err := cfg.LoadMap(cfg.Map)
	if err != nil {
		return err
	}

	restore, err := keyMode()
	if err != nil {
		return fmt.Errorf("interactive terminal required: %w", err)
	}
	defer restore()

	cam := cfg.Camera.CamPos()
	turn := cfg.Movement.Turn * math.Pi / 180
	var spawned []string
	count := 0
	keys := make(chan string)
	keyErr := make(chan error, 1)
	go func() {
		keyboard := bufio.NewReader(os.Stdin)
		for {
			key, err := readKey(keyboard)
			if err != nil {
				keyErr <- err
				return
			}
			keys <- key
		}
	}()
	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	fmt.Print("\x1b[2J")
	for {
		fmt.Print("\x1b[H", cfg.Render(m, cam, cfg.Screen.Width, cfg.Screen.Height))
		fmt.Print("Flèches : bouger. a : poser. x : retirer. q : quitter.")

		select {
		case <-ticker.C:
			moveEntities(cfg, m, cam, tick.Seconds())
		case err := <-keyErr:
			return err
		case key := <-keys:
			switch key {
			case "up":
				cam = move(cfg, m, cam, cfg.Movement.Step)
			case "down":
				cam = move(cfg, m, cam, -cfg.Movement.Step)
			case "left":
				cam.Angle -= turn
			case "right":
				cam.Angle += turn
			case "add":
				name := fmt.Sprintf("spawn%d", count+1)
				added, err := spawn(cfg, m, cam, name)
				if err != nil {
					return err
				}
				if added {
					spawned = append(spawned, name)
					count++
				}
			case "remove":
				if last := len(spawned) - 1; last >= 0 {
					delete(cfg.Entities, spawned[last])
					spawned = spawned[:last]
				}
			case "quit":
				fmt.Println()
				return nil
			}
		}
	}
}

// spawn puts a table one cell in front of the player, if there is room.
func spawn(cfg *rendu.Config, m rendu.Map, cam rendu.CamPos, name string) (bool, error) {
	x, y := cam.X+math.Cos(cam.Angle), cam.Y+math.Sin(cam.Angle)
	if !cfg.Walkable(m, x, y) || cfg.Entities.Blocks(x, y) {
		return false, nil
	}
	// Absolute, so that it is not searched next to the configuration file.
	sprite, err := filepath.Abs("pngegg.png")
	if err != nil {
		return false, err
	}
	err = cfg.AddEntity(name, rendu.Entity{Sprite: sprite, X: x, Y: y, Height: 0.45, Radius: 0.3})
	return err == nil, err
}

// An entity waits instead of walking into the player.
func moveEntities(cfg *rendu.Config, m rendu.Map, cam rendu.CamPos, seconds float64) {
	for _, e := range cfg.Entities {
		x, y := e.NextPatrolStep(seconds)
		next := *e
		next.X, next.Y = x, y
		if !next.Covers(cam.X, cam.Y, bodyRadius) {
			cfg.MoveEntity(m, e, x, y)
		}
	}
}

func move(cfg *rendu.Config, m rendu.Map, cam rendu.CamPos, step float64) rendu.CamPos {
	dx, dy := math.Cos(cam.Angle), math.Sin(cam.Angle)
	margin := math.Copysign(bodyRadius, step)
	free := func(x, y float64) bool {
		return cfg.Walkable(m, x, y) && !cfg.Entities.Blocks(x, y)
	}

	if free(cam.X+dx*(step+margin), cam.Y) {
		cam.X += dx * step
	}
	if free(cam.X, cam.Y+dy*(step+margin)) {
		cam.Y += dy * step
	}
	return cam
}

func readKey(keyboard *bufio.Reader) (string, error) {
	b, err := keyboard.ReadByte()
	if err != nil {
		return "", err
	}
	if b == 'q' || b == 3 {
		return "quit", nil
	}
	switch b {
	case 'a':
		return "add", nil
	case 'x':
		return "remove", nil
	}
	if b != 0x1b {
		return "", nil
	}
	if _, err := keyboard.ReadByte(); err != nil {
		return "", err
	}
	b, err = keyboard.ReadByte()
	if err != nil {
		return "", err
	}
	return map[byte]string{'A': "up", 'B': "down", 'C': "right", 'D': "left"}[b], nil
}

func keyMode() (func(), error) {
	stty := func(args ...string) ([]byte, error) {
		cmd := exec.Command("stty", args...)
		cmd.Stdin = os.Stdin
		return cmd.Output()
	}
	state, err := stty("-g")
	if err != nil {
		return nil, err
	}
	if _, err := stty("-icanon", "-echo", "-isig", "min", "1"); err != nil {
		return nil, err
	}
	return func() { stty(strings.TrimSpace(string(state))) }, nil
}
