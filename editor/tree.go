package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// node is a line of the tree: a folder, or a scene (a folder with a config.json).
type node struct {
	path  string
	name  string
	depth int
	scene bool
}

func listTree(root string, closed map[string]bool) ([]node, error) {
	var nodes []node
	var walk func(dir string, depth int) error
	walk = func(dir string, depth int) error {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			path := filepath.Join(dir, entry.Name())
			_, err := os.Stat(filepath.Join(path, configName))
			n := node{path: path, name: entry.Name(), depth: depth, scene: err == nil}
			nodes = append(nodes, n)
			if !n.scene && !closed[path] {
				if err := walk(path, depth+1); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return nodes, walk(root, 0)
}

var treeKeys = []keyGroup{
	{"Naviguer", [][2]string{{"↑ ↓", "choisir"}, {"Entrée", "ouvrir"}, {"← →", "plier / déplier"}}},
	{"Créer", [][2]string{{"n", "nouvelle scène"}, {"f", "nouveau dossier"}, {"c", "dupliquer"}}},
	{"Gérer", [][2]string{{"r", "renommer"}, {"x", "supprimer"}, {"q", "quitter"}}},
}

// thumbnail draws the map of a scene, centered in the area.
func thumbnail(dir string, width, height int) []string {
	s, err := loadScene(filepath.Join(dir, configName))
	if err != nil {
		return []string{err.Error()}
	}
	cell := 1
	if s.width()*2 <= width {
		cell = 2
	}
	margin := strings.Repeat(" ", max(0, (width-s.width()*cell)/2))
	lines := make([]string, max(0, (height-len(s.grid))/2))
	for _, row := range s.grid {
		line := margin
		for _, char := range row {
			switch def := s.cfg.Tiles[string(char)]; {
			case def.Wall != "":
				line += strings.Repeat("█", cell)
			case def.Sprite != "":
				line += yellow + pad(string(char), cell)
			default:
				line += gray + pad("·", cell)
			}
		}
		lines = append(lines, line)
	}
	return lines
}

func validName(name string) error {
	if name == "" || strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("nom invalide : %q", name)
	}
	return nil
}

// copyScene duplicates a folder. The copy stays at the same depth, so the
// relative paths of its configuration stay valid.
func copyScene(from, to string) error {
	return os.CopyFS(to, os.DirFS(from))
}

func (a *app) browse(root string) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	closed := map[string]bool{}
	selected := 0
	for {
		nodes, err := listTree(root, closed)
		if err != nil {
			return err
		}
		selected = max(0, min(selected, len(nodes)-1))

		rows, cols := a.term.size()
		a.term.draw(screen(rows, cols, treeKeys, func(height int) []string {
			visible := max(1, height-2)
			first := max(0, min(selected-visible/2, len(nodes)-visible))
			var lines []string
			if len(nodes) == 0 {
				lines = append(lines, dim+"(vide : n pour créer une scène)"+reset)
			}
			for i := first; i < min(len(nodes), first+visible); i++ {
				n := nodes[i]
				icon := "▾ "
				if n.scene {
					icon = "◆ "
				} else if closed[n.path] {
					icon = "▸ "
				}
				line := strings.Repeat("  ", n.depth) + icon + n.name
				if i == selected {
					line = reverse + " " + line + " " + reset
				}
				lines = append(lines, line)
			}
			side := min(40, cols/2)
			title := "Aperçu"
			var preview []string
			if selected < len(nodes) && nodes[selected].scene {
				title = nodes[selected].name
				preview = thumbnail(nodes[selected].path, side-4, height-2)
			}
			return beside(box("Scènes — "+root+"/", lines, side, height), box(title, preview, cols-side, height))
		}))

		var current *node
		parent := root
		if len(nodes) > 0 {
			current = &nodes[selected]
			parent = filepath.Dir(current.path)
			if !current.scene {
				parent = current.path
			}
		}

		// ask returns the path of a new item, which must not exist yet.
		ask := func(title, dir, value string) (string, bool) {
			name, ok := a.term.input(title, value)
			if !ok {
				return "", false
			}
			path := filepath.Join(dir, name)
			if err := validName(name); err != nil {
				a.term.failure(err)
				return "", false
			}
			if _, err := os.Stat(path); err == nil {
				a.term.failure(fmt.Errorf("%s existe déjà", path))
				return "", false
			}
			return path, true
		}

		switch a.term.key() {
		case "up":
			selected--
		case "down":
			selected++
		case "left":
			if current != nil && !current.scene {
				closed[current.path] = true
			}
		case "right":
			if current != nil {
				delete(closed, current.path)
			}
		case "enter":
			switch {
			case current == nil:
			case !current.scene:
				closed[current.path] = !closed[current.path]
			default:
				s, err := loadScene(filepath.Join(current.path, configName))
				if err != nil {
					a.term.failure(err)
					break
				}
				a.edit(s)
			}
		case "n":
			path, ok := ask("Nom de la nouvelle scène (dans "+parent+")", parent, "")
			if !ok {
				break
			}
			if err := os.MkdirAll(path, 0o755); err != nil {
				a.term.failure(err)
				break
			}
			s, err := newScene(path, "textures")
			if err == nil {
				err = s.save()
			}
			if err != nil {
				os.Remove(path)
				a.term.failure(err)
				break
			}
			delete(closed, parent)
			a.edit(s)
		case "f":
			if path, ok := ask("Nom du nouveau dossier (dans "+parent+")", parent, ""); ok {
				delete(closed, parent)
				if err := os.Mkdir(path, 0o755); err != nil {
					a.term.failure(err)
				}
			}
		case "r":
			if current == nil {
				break
			}
			if path, ok := ask("Nouveau nom", filepath.Dir(current.path), current.name); ok {
				if err := os.Rename(current.path, path); err != nil {
					a.term.failure(err)
				}
			}
		case "c":
			if current == nil || !current.scene {
				break
			}
			if path, ok := ask("Nom de la copie", filepath.Dir(current.path), current.name+"-copie"); ok {
				if err := copyScene(current.path, path); err != nil {
					a.term.failure(err)
				}
			}
		case "x":
			if current != nil && a.term.confirm("Supprimer définitivement "+current.path+" et tout son contenu ?") {
				if err := os.RemoveAll(current.path); err != nil {
					a.term.failure(err)
				}
			}
		case "q", "ctrl-c":
			return nil
		}
	}
}
