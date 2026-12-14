package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/AnatoleFarenc/3d-Term-View/rendu"
)

const (
	configName = "config.json"
	mapName    = "map.txt"
	maxSize    = 200
)

// Scene is a configuration file and its map. The paths in cfg stay relative to
// the folder of the configuration file, as they are written on disk.
type Scene struct {
	path string // configuration file
	cfg  rendu.Config
	grid [][]byte
}

func (s *Scene) dir() string { return filepath.Dir(s.path) }

func (s *Scene) resolve(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(s.dir(), path)
}

// relative turns a path of the project into one that the configuration can use.
func (s *Scene) relative(path string) (string, error) {
	dir, err := filepath.Abs(s.dir())
	if err != nil {
		return "", err
	}
	target, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(dir, target)
	return filepath.ToSlash(rel), err
}

// newScene creates a walled room that uses the textures of the project.
func newScene(dir, textures string) (*Scene, error) {
	s := &Scene{path: filepath.Join(dir, configName)}
	var paths [3]string
	for i, name := range []string{"mur.png", "sol.png", "plafond.png"} {
		rel, err := s.relative(filepath.Join(textures, name))
		if err != nil {
			return nil, err
		}
		paths[i] = rel
	}
	s.cfg = rendu.Config{
		Map:      mapName,
		Camera:   rendu.CameraConfig{X: 1.5, Y: 1.5},
		Screen:   rendu.ScreenConfig{Width: 168, Height: 40},
		Movement: rendu.MovementConfig{Step: 0.25, Turn: 10},
		FOV:      60,
		Shading:  0.2,
		Floor:    paths[1],
		Ceiling:  paths[2],
		Tiles:    map[string]rendu.Tile{"#": {Wall: paths[0]}, ".": {}},
		Entities: rendu.Entities{},
	}
	s.grid = [][]byte{}
	s.resize(16, 12)
	return s, nil
}

func loadScene(path string) (*Scene, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s := &Scene{path: path}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&s.cfg); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if s.cfg.Tiles == nil {
		s.cfg.Tiles = map[string]rendu.Tile{}
	}
	if s.cfg.Entities == nil {
		s.cfg.Entities = rendu.Entities{}
	}
	for name, e := range s.cfg.Entities {
		if e == nil {
			return nil, fmt.Errorf("%s: entity %q is empty", path, name)
		}
	}

	data, err = os.ReadFile(s.resolve(s.cfg.Map))
	if err != nil {
		return nil, err
	}
	text := strings.TrimRight(strings.ReplaceAll(string(data), "\r", ""), "\n")
	width := 0
	for _, line := range strings.Split(text, "\n") {
		s.grid = append(s.grid, []byte(line))
		width = max(width, len(line))
	}
	s.resize(width, len(s.grid)) // the editor works on a rectangle
	return s, nil
}

func (s *Scene) width() int {
	if len(s.grid) == 0 {
		return 0
	}
	return len(s.grid[0])
}

// floorChar and wallChar return a tile of that kind, to fill new cells.
func (s *Scene) floorChar() byte {
	return s.findTile('.', func(t rendu.Tile) bool { return t.Wall == "" && t.Sprite == "" })
}

func (s *Scene) wallChar() byte {
	return s.findTile('#', func(t rendu.Tile) bool { return t.Wall != "" })
}

func (s *Scene) findTile(preferred byte, match func(rendu.Tile) bool) byte {
	if t, ok := s.cfg.Tiles[string(preferred)]; ok && match(t) {
		return preferred
	}
	for _, char := range s.tileChars() {
		if match(s.cfg.Tiles[string(char)]) {
			return char
		}
	}
	return preferred
}

func (s *Scene) tileChars() []byte {
	var chars []byte
	for _, char := range slices.Sorted(maps.Keys(s.cfg.Tiles)) {
		if len(char) == 1 {
			chars = append(chars, char[0])
		}
	}
	return chars
}

// resize keeps the content at the top left. If the map had a wall border, the
// old border is opened and a new one is built.
func (s *Scene) resize(width, height int) {
	oldWidth, oldHeight := s.width(), len(s.grid)
	floor, wall := s.floorChar(), s.wallChar()
	bordered := oldWidth == 0 || len(s.openBorder()) == 0

	grid := make([][]byte, height)
	for y := range grid {
		grid[y] = bytes.Repeat([]byte{floor}, width)
		if y < oldHeight {
			copy(grid[y], s.grid[y])
		}
	}
	s.grid = grid
	if !bordered || (width == oldWidth && height == oldHeight) {
		return
	}
	for y := range grid {
		for x := range grid[y] {
			switch {
			case x == 0 || y == 0 || x == width-1 || y == height-1:
				grid[y][x] = wall
			case x == oldWidth-1 && y > 0 && y < oldHeight, y == oldHeight-1 && x > 0 && x < oldWidth:
				grid[y][x] = floor
			}
		}
	}
}

// outside names what would not fit inside the border of a smaller map, or "".
// What is already there is ignored when the map does not get smaller that way.
func (s *Scene) outside(width, height int) string {
	out := func(x, y float64) bool {
		return width < s.width() && x >= float64(width-1) || height < len(s.grid) && y >= float64(height-1)
	}
	if out(s.cfg.Camera.X, s.cfg.Camera.Y) {
		return "la caméra"
	}
	for _, name := range slices.Sorted(maps.Keys(s.cfg.Entities)) {
		e := s.cfg.Entities[name]
		if out(e.X, e.Y) || e.To != nil && out(e.To.X, e.To.Y) {
			return "l'entité " + name
		}
	}
	return ""
}

// openBorder lists the cells of the edge of the map that are not walls.
func (s *Scene) openBorder() [][2]int {
	var open [][2]int
	for y, row := range s.grid {
		for x, char := range row {
			edge := x == 0 || y == 0 || x == len(row)-1 || y == len(s.grid)-1
			if edge && s.cfg.Tiles[string(char)].Wall == "" {
				open = append(open, [2]int{x, y})
			}
		}
	}
	return open
}

func (s *Scene) free(x, y float64) bool {
	if x < 0 || y < 0 || int(y) >= len(s.grid) || int(x) >= len(s.grid[int(y)]) {
		return false
	}
	t, ok := s.cfg.Tiles[string(s.grid[int(y)][int(x)])]
	return ok && t.Wall == "" && t.Sprite == ""
}

// warnings lists what does not prevent loading the scene but is probably a mistake.
func (s *Scene) warnings() []string {
	var list []string
	if open := s.openBorder(); len(open) > 0 {
		list = append(list, fmt.Sprintf("la carte n'est pas fermée par des murs (%d case(s), ex. %d,%d)", len(open), open[0][0], open[0][1]))
	}
	if !s.free(s.cfg.Camera.X, s.cfg.Camera.Y) {
		list = append(list, "la caméra n'est pas sur une case libre")
	}
	for _, name := range slices.Sorted(maps.Keys(s.cfg.Entities)) {
		e := s.cfg.Entities[name]
		if !s.free(e.X, e.Y) {
			list = append(list, fmt.Sprintf("l'entité %q n'est pas sur une case libre", name))
		}
		if e.To != nil && !s.free(e.To.X, e.To.Y) {
			list = append(list, fmt.Sprintf("la patrouille de %q finit hors d'une case libre", name))
		}
	}
	return list
}

func (s *Scene) mapText() []byte {
	return append(bytes.Join(s.grid, []byte("\n")), '\n')
}

func (s *Scene) configText(cfg rendu.Config) ([]byte, error) {
	data, err := json.MarshalIndent(&cfg, "", "  ")
	return append(data, '\n'), err
}

// load reads the scene, saved or not, the way the library will: it goes through
// temporary files next to the configuration file.
func (s *Scene) load() (*rendu.Config, rendu.Map, error) {
	var temps []string
	defer func() {
		for _, name := range temps {
			os.Remove(name)
		}
	}()
	write := func(pattern string, data []byte) (string, error) {
		f, err := os.CreateTemp(s.dir(), pattern)
		if err != nil {
			return "", err
		}
		temps = append(temps, f.Name())
		_, err = f.Write(data)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		return f.Name(), err
	}

	mapPath, err := write(".preview-*.txt", s.mapText())
	if err != nil {
		return nil, nil, err
	}
	copied := s.cfg
	copied.Map = filepath.Base(mapPath)
	data, err := s.configText(copied)
	if err != nil {
		return nil, nil, err
	}
	configPath, err := write(".preview-*.json", data)
	if err != nil {
		return nil, nil, err
	}
	cfg, err := rendu.LoadConfig(configPath)
	if err != nil {
		return nil, nil, err
	}
	m, err := cfg.LoadMap(cfg.Map)
	return cfg, m, err
}

// save writes the two files, unless the library would not be able to load them.
func (s *Scene) save() error {
	if _, _, err := s.load(); err != nil {
		return err
	}
	data, err := s.configText(s.cfg)
	if err != nil {
		return err
	}
	mapPath := s.resolve(s.cfg.Map)
	if err := os.MkdirAll(filepath.Dir(mapPath), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(mapPath, s.mapText(), 0o644); err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

// snapshot copies everything that editing can change, for undo.
func (s *Scene) snapshot() *Scene {
	c := &Scene{path: s.path, cfg: s.cfg}
	for _, row := range s.grid {
		c.grid = append(c.grid, bytes.Clone(row))
	}
	c.cfg.Tiles = maps.Clone(s.cfg.Tiles)
	c.cfg.Entities = rendu.Entities{}
	for name, e := range s.cfg.Entities {
		copied := *e
		if e.To != nil {
			to := *e.To
			copied.To = &to
		}
		c.cfg.Entities[name] = &copied
	}
	return c
}

// images lists the PNG files of the project.
func images(root string) []string {
	var list []string
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() && path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "Old") {
			return filepath.SkipDir
		}
		if !d.IsDir() && strings.EqualFold(filepath.Ext(path), ".png") {
			list = append(list, path)
		}
		return nil
	})
	return list
}
