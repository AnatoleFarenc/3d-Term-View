package rendu

import (
	"fmt"
	"os"
	"strings"
)

type Map []string

func (cfg *Config) LoadMap(path_map string) (Map, error) {
	data, err := os.ReadFile(path_map)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(string(data), "\r", ""), "\n"), "\n")
	for y, line := range lines {
		for x := range len(line) {
			if _, ok := cfg.tiles[line[x]]; !ok {
				return nil, fmt.Errorf("%s line %d column %d: unknown character %q", path_map, y+1, x+1, []rune(line[x:])[0])
			}
		}
	}
	return Map(lines), nil
}

func (cfg *Config) Walkable(m Map, x, y float64) bool {
	if x < 0 || y < 0 || int(y) >= len(m) || int(x) >= len(m[int(y)]) {
		return false
	}
	t := cfg.tiles[m[int(y)][int(x)]]
	return t.wall == nil && t.sprite == nil
}
