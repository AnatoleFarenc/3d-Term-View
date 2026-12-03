package rendu

import (
	"fmt"
	"os"
	"strings"
)

type Map []string

func LoadMap(path_map string) (Map, error) {
	data, err := os.ReadFile(path_map)
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(string(data), "\r", ""), "\n"), "\n")
	for y, line := range lines {
		if i := strings.IndexFunc(line, func(r rune) bool { return !strings.ContainsRune("#.T", r) }); i >= 0 {
			return nil, fmt.Errorf("%s line %d: unknow character %q", path_map, y+1, line[i:])
		}
	}
	return Map(lines), nil
}
