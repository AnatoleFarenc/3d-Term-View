package rendu

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

type Config struct {
	Map      string          `json:"map"`
	Camera   CameraConfig    `json:"camera"`
	Screen   ScreenConfig    `json:"screen"`
	Movement MovementConfig  `json:"movement"`
	FOV      float64         `json:"fov"`
	Shading  float64         `json:"shading"`
	Floor    string          `json:"floor"`
	Ceiling  string          `json:"ceiling"`
	Tiles    map[string]Tile `json:"tiles"`
	Entities Entities        `json:"entities"`

	floor, ceiling Texture
	tiles          map[byte]tile
}

type CameraConfig struct {
	X     float64 `json:"x"`
	Y     float64 `json:"y"`
	Angle float64 `json:"angle"`
}

type ScreenConfig struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

type MovementConfig struct {
	Step float64 `json:"step"`
	Turn float64 `json:"turn"`
}

type Tile struct {
	Wall   string  `json:"wall"`
	Sprite string  `json:"sprite"`
	Height float64 `json:"height"`
}

type tile struct {
	wall, sprite *Texture
	height       float64
}

func (c CameraConfig) CamPos() CamPos {
	return CamPos{X: c.X, Y: c.Y, Angle: c.Angle * math.Pi / 180}
}

func LoadConfig(path string) (*Config, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var cfg Config
	decoder := json.NewDecoder(f)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := cfg.load(filepath.Dir(path)); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &cfg, nil
}

func (cfg *Config) load(dir string) error {
	if cfg.Screen.Width <= 0 || cfg.Screen.Height <= 0 {
		return fmt.Errorf("screen width and height must be positive")
	}
	if cfg.Movement.Step < 0 || cfg.Movement.Step >= 1 {
		return fmt.Errorf("movement step must be at least 0 and less than 1")
	}
	if cfg.FOV <= 0 || cfg.FOV >= 180 {
		return fmt.Errorf("fov must be between 0 and 180 degrees")
	}
	if cfg.Shading < 0 {
		return fmt.Errorf("shading must not be negative")
	}

	resolve := func(path string) string {
		if path == "" || filepath.IsAbs(path) {
			return path
		}
		return filepath.Join(dir, path)
	}
	cfg.Map = resolve(cfg.Map)

	loaded := map[string]*Texture{}
	texture := func(path string) (*Texture, error) {
		path = resolve(path)
		if t, ok := loaded[path]; ok {
			return t, nil
		}
		t, err := LoadTexture(path)
		if err != nil {
			return nil, err
		}
		loaded[path] = &t
		return &t, nil
	}

	floor, err := texture(cfg.Floor)
	if err != nil {
		return fmt.Errorf("floor: %w", err)
	}
	ceiling, err := texture(cfg.Ceiling)
	if err != nil {
		return fmt.Errorf("ceiling: %w", err)
	}
	cfg.floor, cfg.ceiling = *floor, *ceiling

	cfg.tiles = map[byte]tile{}
	for char, def := range cfg.Tiles {
		if len(char) != 1 {
			return fmt.Errorf("tile %q: must be a single ASCII character", char)
		}
		if def.Wall != "" && def.Sprite != "" {
			return fmt.Errorf("tile %q: cannot be both a wall and a sprite", char)
		}

		t := tile{height: def.Height}
		if def.Wall != "" {
			if t.wall, err = texture(def.Wall); err != nil {
				return fmt.Errorf("tile %q: %w", char, err)
			}
		}
		if def.Sprite != "" {
			if def.Height <= 0 {
				return fmt.Errorf("tile %q: a sprite needs a positive height", char)
			}
			if t.sprite, err = texture(def.Sprite); err != nil {
				return fmt.Errorf("tile %q: %w", char, err)
			}
		}
		cfg.tiles[char[0]] = t
	}

	for name, e := range cfg.Entities {
		if e == nil || e.Height <= 0 {
			return fmt.Errorf("entity %q: needs a positive height", name)
		}
		if e.Radius < 0 || e.Speed < 0 {
			return fmt.Errorf("entity %q: radius and speed must not be negative", name)
		}
		if e.tex, err = texture(e.Sprite); err != nil {
			return fmt.Errorf("entity %q: %w", name, err)
		}
		e.start = Point{X: e.X, Y: e.Y}
	}
	return nil
}
