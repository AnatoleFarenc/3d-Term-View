package main

import (
	"fmt"
	"maps"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/AnatoleFarenc/3d-Term-View/rendu"
)

type editor struct {
	*app
	s       *Scene
	x, y    int // cursor
	brush   byte
	zoom    int // index in zooms, or -1: the largest that shows the whole map
	dirty   bool
	status  string
	history []*Scene

	corner *[2]int // first corner of a rectangle
	moving string  // entity being moved
	patrol string  // entity whose patrol end is being set
}

// change must be called before every modification.
func (e *editor) change() {
	e.history = append(e.history, e.s.snapshot())
	if len(e.history) > 100 {
		e.history = e.history[1:]
	}
	e.dirty = true
}

func (e *editor) names() []string {
	return slices.Sorted(maps.Keys(e.s.cfg.Entities))
}

// entityAt returns the first entity of the cell.
func (e *editor) entityAt(x, y int) (string, bool) {
	for _, name := range e.names() {
		if ent := e.s.cfg.Entities[name]; int(ent.X) == x && int(ent.Y) == y {
			return name, true
		}
	}
	return "", false
}

func cameraArrow(angle float64) string {
	turn := math.Mod(math.Mod(angle, 360)+360, 360)
	return []string{">", "v", "<", "^"}[int(math.Round(turn/90))%4]
}

// zooms are the sizes of a cell on screen: columns and lines.
var zooms = [][2]int{{2, 1}, {4, 2}, {6, 3}}

// cell draws one cell of the map as lines of the zoomed size.
func (e *editor) cell(x, y int, size [2]int) []string {
	char := e.s.grid[y][x]
	def := e.s.cfg.Tiles[string(char)]
	symbol, color, fill := string(char), gray, false
	switch {
	case def.Wall != "":
		color, fill = "\x1b[37;100m", true
	case def.Sprite != "":
		color = yellow
	}
	mark := func(s, c string) { symbol, color, fill = s, c, false }
	for _, ent := range e.s.cfg.Entities {
		if ent.To != nil && int(ent.To.X) == x && int(ent.To.Y) == y {
			mark("+", "\x1b[1;35m")
		}
	}
	if name, ok := e.entityAt(x, y); ok {
		mark(string([]rune(name)[0]), "\x1b[1;36m")
	}
	if int(e.s.cfg.Camera.X) == x && int(e.s.cfg.Camera.Y) == y {
		mark(cameraArrow(e.s.cfg.Camera.Angle), "\x1b[1;32m")
	}
	if c := e.corner; c != nil && x >= min(c[0], e.x) && x <= max(c[0], e.x) && y >= min(c[1], e.y) && y <= max(c[1], e.y) {
		color += "\x1b[44m"
	}
	if x == e.x && y == e.y {
		color += reverse
	}

	width, height := size[0], size[1]
	lines := make([]string, height)
	for i := range lines {
		text := strings.Repeat(" ", width)
		switch {
		case fill:
			text = strings.Repeat(symbol, width)
		case i == height/2:
			left := (width - 1) / 2
			text = strings.Repeat(" ", left) + symbol + strings.Repeat(" ", width-1-left)
		}
		lines[i] = color + text + reset
	}
	return lines
}

// mapLines draws the part of the map around the cursor, centered in the area.
func (e *editor) mapLines(width, height int) []string {
	zoom := e.zoom
	if zoom < 0 {
		zoom = 0
		for i, size := range zooms {
			if e.s.width()*size[0] <= width && len(e.s.grid)*size[1] <= height {
				zoom = i
			}
		}
	}
	size := zooms[zoom]
	columns := max(1, min(e.s.width(), width/size[0]))
	rows := max(1, min(len(e.s.grid), height/size[1]))
	left := max(0, min(e.x-columns/2, e.s.width()-columns))
	top := max(0, min(e.y-rows/2, len(e.s.grid)-rows))

	margin := strings.Repeat(" ", max(0, (width-columns*size[0])/2))
	lines := make([]string, max(0, (height-rows*size[1])/2))
	for y := top; y < top+rows; y++ {
		block := make([]string, size[1])
		for x := left; x < left+columns; x++ {
			for i, part := range e.cell(x, y, size) {
				block[i] += part
			}
		}
		for _, line := range block {
			lines = append(lines, margin+line)
		}
	}
	return lines
}

func describeShort(t rendu.Tile) string {
	switch {
	case t.Wall != "":
		return "mur"
	case t.Sprite != "":
		return fmt.Sprintf("objet, hauteur %g", t.Height)
	}
	return "sol"
}

var editorKeys = []keyGroup{
	{"Dessin", [][2]string{{"↑↓←→", "curseur"}, {"Espace", "peindre"}, {"1-9", "pinceau"}, {"r", "rectangle"}, {"t", "type case"}}},
	{"Entités", [][2]string{{"e", "modifier"}, {"m", "déplacer"}, {"o", "patrouille"}, {"x", "supprimer"}, {"Échap", "lâcher"}}},
	{"Carte", [][2]string{{"l / L", "largeur -/+"}, {"h / H", "hauteur -/+"}, {"g", "taille"}, {"c", "caméra ici"}, {"d", "tourner"}}},
	{"Vue/fichier", [][2]string{{"+ / -", "zoom"}, {"v", "aperçu 3D"}, {"s", "sauvegarder"}, {"u", "annuler"}, {"q", "retour"}}},
}

// sidebar lists the brushes and what is under the cursor.
func (e *editor) sidebar() []string {
	lines := []string{bold + "Pinceaux" + reset}
	for i, char := range e.s.tileChars() {
		def := e.s.cfg.Tiles[string(char)]
		kind := "sol"
		if def.Wall != "" {
			kind = "mur " + filepath.Base(def.Wall)
		} else if def.Sprite != "" {
			kind = "objet " + filepath.Base(def.Sprite)
		}
		item := fmt.Sprintf(" %d  %c  %s ", i+1, char, kind)
		if char == e.brush {
			item = reverse + item + reset
		}
		lines = append(lines, item)
	}

	lines = append(lines, "", bold+"Curseur"+reset,
		fmt.Sprintf(" case %d,%d sur %dx%d", e.x, e.y, e.s.width(), len(e.s.grid)),
		" "+describeShort(e.s.cfg.Tiles[string(e.s.grid[e.y][e.x])]))
	if name, ok := e.entityAt(e.x, e.y); ok {
		ent := e.s.cfg.Entities[name]
		lines = append(lines, " entité "+cyan+name+reset,
			fmt.Sprintf(" hauteur %g, rayon %g", ent.Height, ent.Radius))
	}

	lines = append(lines, "", bold+"Entités"+reset)
	for _, name := range e.names() {
		ent := e.s.cfg.Entities[name]
		lines = append(lines, fmt.Sprintf(" %s  (%d,%d)", name, int(ent.X), int(ent.Y)))
	}
	if len(e.s.cfg.Entities) == 0 {
		lines = append(lines, gray+" aucune"+reset)
	}
	return lines
}

func (e *editor) view() []string {
	rows, cols := e.term.size()
	status := e.status
	switch {
	case e.corner != nil:
		status = "Rectangle : allez au coin opposé puis r."
	case e.moving != "":
		status = "Déplacement de " + e.moving + " : allez à la destination puis m."
	case e.patrol != "":
		status = "Patrouille de " + e.patrol + " : allez à l'autre bout puis o (sur l'entité : aucune)."
	}
	title := e.s.path
	if e.dirty {
		title += " • modifié"
	}

	return screen(rows, cols, editorKeys, func(height int) []string {
		side := 0
		if cols >= 80 {
			side = 34
		}
		content := e.mapLines(cols-side-4, height-3)
		for len(content) < height-3 {
			content = append(content, "")
		}
		content = append(content[:max(0, height-3)], yellow+status)
		panel := box(title, content, cols-side, height)
		if side == 0 {
			return panel
		}
		return beside(panel, box("Détails", e.sidebar(), side, height))
	})
}

func (a *app) edit(s *Scene) {
	e := &editor{app: a, s: s, brush: s.wallChar(), zoom: -1}
	e.x, e.y = min(1, s.width()-1), min(1, len(s.grid)-1)
	for {
		e.term.draw(e.view())
		key := e.term.key()
		e.status = ""
		switch key {
		case "up":
			e.y = max(0, e.y-1)
		case "down":
			e.y = min(len(e.s.grid)-1, e.y+1)
		case "left":
			e.x = max(0, e.x-1)
		case "right":
			e.x = min(e.s.width()-1, e.x+1)
		case " ", "enter":
			if e.s.grid[e.y][e.x] != e.brush {
				e.change()
				e.s.grid[e.y][e.x] = e.brush
			}
		case "tab":
			chars := e.s.tileChars()
			e.brush = chars[(slices.Index(chars, e.brush)+1)%len(chars)]
		case "r":
			e.rectangle()
		case "t":
			e.newTile()
		case "g":
			e.askSize()
		case "L":
			e.resize(e.s.width()+1, len(e.s.grid))
		case "l":
			e.resize(e.s.width()-1, len(e.s.grid))
		case "H":
			e.resize(e.s.width(), len(e.s.grid)+1)
		case "h":
			e.resize(e.s.width(), len(e.s.grid)-1)
		case "+", "=":
			e.zoom = min(len(zooms)-1, max(0, e.zoom)+1)
		case "-":
			e.zoom = max(0, e.zoom-1)
		case "u":
			e.undo()
		case "e":
			e.editEntity()
		case "m":
			e.moveEntity()
		case "o":
			e.setPatrol()
		case "x":
			if name, ok := e.entityAt(e.x, e.y); ok && e.term.confirm("Supprimer l'entité "+name+" ?") {
				e.change()
				delete(e.s.cfg.Entities, name)
			}
		case "c":
			e.change()
			e.s.cfg.Camera.X, e.s.cfg.Camera.Y = float64(e.x)+0.5, float64(e.y)+0.5
		case "d":
			e.change()
			e.s.cfg.Camera.Angle = math.Mod(e.s.cfg.Camera.Angle+90, 360)
		case "v":
			if err := e.preview(e.s); err != nil {
				e.term.failure(err)
			}
		case "s":
			e.save()
		case "esc":
			e.corner, e.moving, e.patrol = nil, "", ""
		case "q", "ctrl-c":
			if !e.dirty || e.term.confirm("Quitter sans sauvegarder les modifications ?") {
				return
			}
		default:
			chars := e.s.tileChars()
			if len(key) == 1 && key[0] >= '1' && key[0] <= '9' && int(key[0]-'1') < len(chars) {
				e.brush = chars[key[0]-'1']
			}
		}
	}
}

func (e *editor) rectangle() {
	c := e.corner
	if c == nil {
		e.corner = &[2]int{e.x, e.y}
		return
	}
	e.change()
	for y := min(c[1], e.y); y <= max(c[1], e.y); y++ {
		for x := min(c[0], e.x); x <= max(c[0], e.x); x++ {
			e.s.grid[y][x] = e.brush
		}
	}
	e.corner = nil
}

func (e *editor) undo() {
	last := len(e.history) - 1
	if last < 0 {
		e.status = "Rien à annuler."
		return
	}
	e.s, e.history, e.dirty = e.history[last], e.history[:last], true
	e.x, e.y = min(e.x, e.s.width()-1), min(e.y, len(e.s.grid)-1)
	if _, ok := e.s.cfg.Tiles[string(e.brush)]; !ok {
		e.brush = e.s.wallChar()
	}
	e.corner, e.moving, e.patrol = nil, "", ""
}

func (e *editor) save() {
	if err := e.s.save(); err != nil {
		e.term.failure(err)
		return
	}
	e.dirty = false
	e.status = "Sauvegardé."
	if warnings := e.s.warnings(); len(warnings) > 0 {
		e.term.message("Sauvegardé, avec des avertissements", warnings...)
	}
}

func (e *editor) askSize() {
	width, ok := e.term.number(fmt.Sprintf("Largeur en cases (3 à %d)", maxSize), float64(e.s.width()))
	if !ok {
		return
	}
	height, ok := e.term.number(fmt.Sprintf("Hauteur en cases (3 à %d)", maxSize), float64(len(e.s.grid)))
	if !ok {
		return
	}
	e.resize(int(width), int(height))
}

// resize changes the size of the map, unless the camera or an entity would be left out.
func (e *editor) resize(width, height int) {
	if width < 3 || height < 3 || width > maxSize || height > maxSize {
		e.status = fmt.Sprintf("La carte doit faire de 3 à %d cases de côté.", maxSize)
		return
	}
	if name := e.s.outside(width, height); name != "" {
		e.status = "Impossible de réduire : déplacez d'abord " + name + "."
		return
	}
	e.change()
	e.s.resize(width, height)
	e.x, e.y = min(e.x, width-1), min(e.y, height-1)
	e.corner = nil
}

// chooseImage returns the path of an image of the project, relative to the
// scene. An image imported from elsewhere is copied into folder.
func (e *editor) chooseImage(title, current, folder string) (string, bool) {
	list := images(".")
	items := append([]string{"+ Importer une image depuis le disque…"}, list...)
	selected := 0
	for i, path := range list {
		if rel, err := e.s.relative(path); err == nil && rel == current {
			selected = i + 1
		}
	}
	i, ok := e.term.choose(title, items, selected)
	if !ok {
		return "", false
	}
	var path string
	if i == 0 {
		source, ok := e.term.input("Chemin de l'image (ou glissez le fichier ici), copiée dans "+folder+"/", "")
		if !ok || source == "" {
			return "", false
		}
		var err error
		if path, err = importImage(source, folder); err != nil {
			e.term.failure(err)
			return "", false
		}
	} else {
		path = list[i-1]
	}
	rel, err := e.s.relative(path)
	if err != nil {
		e.term.failure(err)
		return "", false
	}
	return rel, true
}

func (e *editor) newTile() {
	char, ok := e.term.input("Caractère de la case dans map.txt (un seul ; existant = modifier)", "")
	if !ok {
		return
	}
	if len(char) != 1 || char[0] <= ' ' || char[0] > '~' {
		e.status = "Il faut un seul caractère ASCII visible."
		return
	}
	kind, ok := e.term.choose("Type de case", []string{"Mur", "Objet (sprite)", "Sol vide"}, 0)
	if !ok {
		return
	}
	def := e.s.cfg.Tiles[char]
	var tile rendu.Tile
	switch kind {
	case 0:
		if tile.Wall, ok = e.chooseImage("Image du mur", def.Wall, "textures"); !ok {
			return
		}
	case 1:
		if tile.Sprite, ok = e.chooseImage("Image de l'objet", def.Sprite, "sprites"); !ok {
			return
		}
		if def.Height <= 0 {
			def.Height = 0.5
		}
		if tile.Height, ok = e.term.number("Hauteur en cases", def.Height); !ok {
			return
		}
		if tile.Height <= 0 {
			e.status = "La hauteur doit être positive."
			return
		}
	}
	e.change()
	e.s.cfg.Tiles[char] = tile
	e.brush = char[0]
}

func (e *editor) editEntity() {
	name, exists := e.entityAt(e.x, e.y)
	ent := rendu.Entity{X: float64(e.x) + 0.5, Y: float64(e.y) + 0.5, Height: 0.5, Radius: 0.3, Speed: 1}
	if exists {
		ent = *e.s.cfg.Entities[name]
	} else {
		var ok bool
		if name, ok = e.term.input("Nom de la nouvelle entité", ""); !ok {
			return
		}
		if _, taken := e.s.cfg.Entities[name]; taken || name == "" {
			e.status = "Nom vide ou déjà pris."
			return
		}
	}

	var ok bool
	if ent.Sprite, ok = e.chooseImage("Image de "+name, ent.Sprite, "sprites"); !ok {
		return
	}
	if ent.Height, ok = e.term.number("Hauteur en cases", ent.Height); !ok {
		return
	}
	if ent.Radius, ok = e.term.number("Rayon bloquant (0 : traversable)", ent.Radius); !ok {
		return
	}
	if ent.Speed, ok = e.term.number("Vitesse de patrouille (cases par seconde)", ent.Speed); !ok {
		return
	}
	if ent.Height <= 0 || ent.Radius < 0 || ent.Speed < 0 {
		e.status = "Hauteur positive, rayon et vitesse non négatifs."
		return
	}
	e.change()
	e.s.cfg.Entities[name] = &ent
}

func (e *editor) moveEntity() {
	if e.moving == "" {
		if name, ok := e.entityAt(e.x, e.y); ok {
			e.moving, e.patrol, e.corner = name, "", nil
		}
		return
	}
	e.change()
	ent := e.s.cfg.Entities[e.moving]
	ent.X, ent.Y = float64(e.x)+0.5, float64(e.y)+0.5
	e.moving = ""
}

func (e *editor) setPatrol() {
	if e.patrol == "" {
		if name, ok := e.entityAt(e.x, e.y); ok {
			e.patrol, e.moving, e.corner = name, "", nil
		}
		return
	}
	e.change()
	ent := e.s.cfg.Entities[e.patrol]
	ent.To = nil
	if int(ent.X) != e.x || int(ent.Y) != e.y {
		ent.To = &rendu.Point{X: float64(e.x) + 0.5, Y: float64(e.y) + 0.5}
	}
	e.patrol = ""
}
