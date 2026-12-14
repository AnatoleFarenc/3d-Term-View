package main

import (
	"bufio"
	"fmt"
	"github.com/AnatoleFarenc/3d-Term-View/rendu"
	"math"
	"os"
	"os/exec"
	"strings"
)

const (
	defaultConfig = "config.json"
	bodyRadius    = 0.2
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
	keyboard := bufio.NewReader(os.Stdin)

	fmt.Print("\x1b[2J")
	for {
		fmt.Print("\x1b[H", cfg.Render(m, cam, cfg.Screen.Width, cfg.Screen.Height))
		fmt.Print("Flèches : avancer, reculer, tourner. q : quitter.")

		key, err := readKey(keyboard)
		if err != nil {
			return err
		}
		switch key {
		case "up":
			cam = move(cfg, m, cam, cfg.Movement.Step)
		case "down":
			cam = move(cfg, m, cam, -cfg.Movement.Step)
		case "left":
			cam.Angle -= turn
		case "right":
			cam.Angle += turn
		case "quit":
			fmt.Println()
			return nil
		}
	}
}

func move(cfg *rendu.Config, m rendu.Map, cam rendu.CamPos, step float64) rendu.CamPos {
	dx, dy := math.Cos(cam.Angle), math.Sin(cam.Angle)
	margin := math.Copysign(bodyRadius, step)

	if cfg.Walkable(m, cam.X+dx*(step+margin), cam.Y) {
		cam.X += dx * step
	}
	if cfg.Walkable(m, cam.X, cam.Y+dy*(step+margin)) {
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
