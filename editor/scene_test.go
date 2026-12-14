package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/AnatoleFarenc/3d-Term-View/rendu"
)

func TestSaveAndReload(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "group", "room")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	s, err := newScene(dir, "../textures")
	if err != nil {
		t.Fatal(err)
	}
	sprite, err := s.relative("../pngegg.png")
	if err != nil {
		t.Fatal(err)
	}
	s.cfg.Entities["guard"] = &rendu.Entity{Sprite: sprite, X: 3.5, Y: 2.5, Height: 0.5, To: &rendu.Point{X: 5.5, Y: 2.5}, Speed: 1}
	s.grid[4][4] = '#'
	if err := s.save(); err != nil {
		t.Fatal(err)
	}

	loaded, err := loadScene(s.path)
	if err != nil {
		t.Fatal(err)
	}
	if string(loaded.mapText()) != string(s.mapText()) {
		t.Errorf("map changed:\n%s", loaded.mapText())
	}
	if e := loaded.cfg.Entities["guard"]; e == nil || e.To == nil || e.To.X != 5.5 {
		t.Errorf("entity lost: %+v", e)
	}
	if w := loaded.warnings(); len(w) != 0 {
		t.Errorf("warnings: %v", w)
	}
	cfg, m, err := loaded.load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.Render(m, cfg.Camera.CamPos(), 40, 12)

	files, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range files {
		names = append(names, f.Name())
	}
	if !slices.Equal(names, []string{configName, mapName}) {
		t.Errorf("files: %v", names)
	}
}

func TestResizeKeepsBorder(t *testing.T) {
	s, err := newScene(t.TempDir(), "../textures")
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range [][2]int{{30, 20}, {5, 4}} {
		s.resize(size[0], size[1])
		if s.width() != size[0] || len(s.grid) != size[1] || len(s.openBorder()) != 0 {
			t.Fatalf("%v:\n%s", size, s.mapText())
		}
		for y := 1; y < size[1]-1; y++ {
			for x := 1; x < size[0]-1; x++ {
				if s.grid[y][x] != '.' {
					t.Fatalf("%v: wall left inside:\n%s", size, s.mapText())
				}
			}
		}
	}
}

func TestParseKeys(t *testing.T) {
	got := parseKeys([]byte("\x1b[Aé\r\x1b"))
	if want := []string{"up", "é", "enter", "esc"}; !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestShrinkKeepsContent(t *testing.T) {
	s, err := newScene(t.TempDir(), "../textures")
	if err != nil {
		t.Fatal(err)
	}
	s.cfg.Entities["guard"] = &rendu.Entity{X: 10.5, Y: 2.5}
	if s.outside(11, 12) == "" || s.outside(12, 12) != "" || s.outside(16, 5) != "" {
		t.Errorf("outside: %q %q %q", s.outside(11, 12), s.outside(12, 12), s.outside(16, 5))
	}
}
