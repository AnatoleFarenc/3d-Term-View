# 3d-Term-View

A small 3D rendering library for the terminal, written in Go using only the standard library. It renders a first-person view of a map described in a text file. Import the `rendu` package in your own program, or run the included demo.

- Raycasting with the DDA algorithm
- Textured walls, floor and ceiling, darkened with distance
- Objects drawn as sprites that always face the camera
- Entities: sprites with a free position that can move
- 24-bit color output using the `▀` character (2 pixels per character)
- Map, textures and settings defined in a JSON file

## Requirements

- A terminal with 24-bit color support
- Linux, WSL or macOS for the demo (it reads the keyboard through the `stty` command)

## Running the demo

```sh
git clone https://github.com/AnatoleFarenc/3d-Term-View.git
cd 3d-Term-View
go run .
```

To use another configuration file: `go run . other.json`.

| Key | Action |
|---|---|
| Up / Down arrow | move forward / backward |
| Left / Right arrow | turn |
| `a` | put a table in front of you |
| `x` | remove the last table you put |
| `q` | quit |

## Scene editor

`editor/` is a terminal program that builds scenes: a map and its configuration file.

```sh
go run ./editor              # scenes of the scenes/ folder
go run ./editor config.json  # edit one configuration file
go run . scenes/myroom/config.json  # play a scene
```

Run it from the root of the repository: it lists the PNG images found there, and new scenes use `textures/`.

The first screen is a tree of folders and scenes. A scene is a folder with a `config.json` and a `map.txt`.

| Key | Action in the tree |
|---|---|
| Enter | open a scene, or open and close a folder |
| `n` / `f` | new scene / new folder |
| `r` / `c` / `x` | rename / duplicate / delete |
| `q` | quit |

| Key | Action in a scene |
|---|---|
| arrows | move the cursor |
| space | paint the cell with the brush (`1`–`9` or Tab to choose it) |
| `r` | rectangle: once on each corner |
| `t` | create or change a tile type (wall, sprite or floor) |
| `e` / `x` | create or change / delete an entity |
| `m` | move an entity: once on it, once on the destination |
| `o` | patrol: once on the entity, once on the other end |
| `c` / `d` | put the camera here / turn it |
| `L` / `l`, `H` / `h` | make the map wider / narrower, taller / shorter |
| `g` | resize the map to an exact size |
| `+` / `-` | zoom the map in / out |
| `v` | walk in the scene in 3D |
| `u` / `s` | undo / save |
| `q` | back |

When `t` or `e` asks for an image, the first choice imports one from anywhere on the disk: a PNG, JPEG or GIF file is copied as PNG into `textures/` (walls) or `sprites/` (objects and entities). Transparency is what gives a sprite its shape, so prefer a PNG with a transparent background.

Saved scenes refer to images with relative paths: if you move a scene to another depth, its paths break. Screen size, movement, field of view and shading are edited by hand in `config.json`.

## Screen size

The image size is set with `screen` in `config.json`. `width` is a number of terminal columns and `height` a number of terminal lines. The demo needs one extra line for the help text.

| Size | Setting | Terminal needed | Use |
|---|---|---|---|
| Small | `"screen": { "width": 80, "height": 24 }` | 80 × 25 | standard terminal window, coarse image |
| Default | `"screen": { "width": 168, "height": 40 }` | 168 × 41 | fits most formats: a maximized window, with little or no zooming out |
| Large | `"screen": { "width": 320, "height": 96 }` | 320 × 97 | most detailed, requires zooming out |

### Zooming out

A terminal does not usually show 168 columns, let alone 320, in a small window or at a large font size. Zooming out makes the characters smaller, so more of them fit in the window. Do it **before** starting the demo, with the window maximized.

| Terminal | Zoom out | Zoom back in |
|---|---|---|
| Most Linux terminals, Windows Terminal | `Ctrl` + `-` | `Ctrl` + `+` |
| macOS Terminal, iTerm2 | `Cmd` + `-` | `Cmd` + `+` |
| VS Code | `Ctrl` + `-` (`Cmd` on macOS) | `Ctrl` + `=` |

In VS Code, this shortcut zooms the whole window. To shrink only the terminal text, lower the `terminal.integrated.fontSize` setting, and enlarge or maximize the terminal panel.

Run `stty size` to check the current size of your terminal: it prints the number of lines, then the number of columns.

If the image looks broken into pieces or scrolls, the terminal is too small: zoom out further or choose a smaller size. Larger images also send more data to the terminal for each frame, so movement may feel slower.

## The map

A text file with one character per cell, north at the top:

```
#########
#.......#
#.....T.#
#.......#
####.####
#.......#
#########
```

Every character must be declared in `tiles`. The provided map uses `#` (wall), `.` (floor) and `T` (table).

## Configuration

The `config.json` file:

| Key | Purpose |
|---|---|
| `map` | map file |
| `camera` | starting position `x`, `y` (in cells, `.5` = center) and `angle` in degrees: 0 is east, 90 south, 180 west, 270 north |
| `screen` | image size: `width` columns, `height` lines |
| `movement` | `step`: distance per key press, in cells (less than 1); `turn`: rotation per key press, in degrees |
| `fov` | field of view in degrees |
| `shading` | darkening with distance (0 = none) |
| `floor`, `ceiling` | PNG textures for the floor and ceiling |
| `tiles` | meaning of each map character |
| `entities` | movable sprites, by name (optional) |

Paths are relative to the folder of the configuration file. An unknown key causes an error.

### Adding a wall or an object

```json
"tiles": {
  "#": { "wall": "textures/mur.png" },
  ".": {},
  "B": { "wall": "textures/plafond.png" },
  "C": { "sprite": "textures/chest.png", "height": 0.3 }
}
```

- `wall`: a solid textured block
- `sprite`: an object standing on the floor, `height` cells tall; transparent margins of the image are trimmed
- `{}`: empty floor

A map character must be a single ASCII character. `chest.png` is only an example: the file is not provided.

### Adding an entity

An entity is a sprite that is not tied to a map cell, for example an enemy or a moving obstacle. Entities are **not** declared in the map file: they need no character and no entry in `tiles`, only an entry in `entities` in the configuration file, which gives their position. Each one has a unique name:

```json
"entities": {
  "table": {
    "sprite": "pngegg.png",
    "x": 2.5, "y": 5.5,
    "to": { "x": 4.5, "y": 5.5 },
    "speed": 1,
    "height": 0.45,
    "radius": 0.5
  }
}
```

| Key | Purpose |
|---|---|
| `sprite` | PNG image |
| `x`, `y` | starting position, in cells |
| `height` | height in cells (positive) |
| `radius` | half the side of the square it blocks (0 = can be walked through) |
| `to` | other end of a back-and-forth patrol (optional) |
| `speed` | patrol speed, in cells per second |

In the provided configuration, the table goes back and forth in front of the exit of the first room of `maps/donjon.txt`: it blocks the way, then clears it. It stops rather than walk into the player.

Positions are those of one map: if you change `map`, adjust or remove the entities.

## Using the library

Add the module to your project:

```sh
go get github.com/AnatoleFarenc/3d-Term-View
```

The `rendu` package does not read the keyboard or print anything: it returns a string, and your program decides when to display it. A complete program:

```go
package main

import (
	"fmt"
	"log"

	"github.com/AnatoleFarenc/3d-Term-View/rendu"
)

func main() {
	cfg, err := rendu.LoadConfig("config.json")
	if err != nil {
		log.Fatal(err)
	}
	m, err := cfg.LoadMap(cfg.Map)
	if err != nil {
		log.Fatal(err)
	}
	cam := cfg.Camera.CamPos()           // starting position from config.json
	fmt.Print(cfg.Render(m, cam, 80, 24)) // 80 columns, 24 lines
}
```

Your project needs its own configuration file, map and textures (see [The map](#the-map) and [Configuration](#configuration)).

To move the camera, change `cam.X`, `cam.Y` and `cam.Angle` (in radians), then call `Render` again. `cfg.Walkable(m, x, y)` tells whether a point is free floor. `main.go` shows a full keyboard loop.

### Using entities

Entities are declared in the configuration file (see [Adding an entity](#adding-an-entity)) and loaded by `LoadConfig` into `cfg.Entities`.

**The library does not move or refresh anything by itself.** `Render` draws the entities where they are when it is called. To see them move, your program needs a loop that moves them, then calls `Render` again:

```go
package main

import (
	"fmt"
	"log"
	"time"

	"github.com/AnatoleFarenc/3d-Term-View/rendu"
)

const tick = 100 * time.Millisecond

func main() {
	cfg, err := rendu.LoadConfig("config.json")
	if err != nil {
		log.Fatal(err)
	}
	m, err := cfg.LoadMap(cfg.Map)
	if err != nil {
		log.Fatal(err)
	}
	cam := cfg.Camera.CamPos()

	ticker := time.NewTicker(tick)
	defer ticker.Stop()

	fmt.Print("\x1b[2J") // clear the screen once
	for range ticker.C {
		for _, e := range cfg.Entities {
			x, y := e.NextPatrolStep(tick.Seconds())
			cfg.MoveEntity(m, e, x, y)
		}
		fmt.Print("\x1b[H", cfg.Render(m, cam, cfg.Screen.Width, cfg.Screen.Height))
	}
}
```

Press `Ctrl` + `C` to stop it.

To move one entity yourself, for example an enemy with its own behaviour, find it by name:

```go
if table, ok := cfg.Entities["table"]; ok {
	cfg.MoveEntity(m, table, table.X+0.1, table.Y)
}
```

#### Creating and removing entities

`AddEntity` creates an entity while the program runs. It takes the same settings as the configuration file, and the name must be free:

```go
err := cfg.AddEntity("goblin", rendu.Entity{
	Sprite: "pngegg.png", // relative to the folder of the configuration file
	X:      6.5,
	Y:      3.5,
	Height: 0.6,
	Radius: 0.3,
	To:     &rendu.Point{X: 2.5, Y: 3.5}, // optional patrol
	Speed:  1,
})
if err != nil {
	log.Fatal(err) // name taken, bad value or unreadable image
}
```

`cfg.Entities` is a Go map, so removing an entity is:

```go
delete(cfg.Entities, "goblin") // does nothing if there is no such name
```

Always create entities with `AddEntity`: one put directly in the map has no image, and `Render` would crash. `AddEntity` does not check the position, so call `cfg.Walkable` and `cfg.Entities.Blocks` first if it matters. Each image file is read once, however many entities use it.

#### Functions

| Function | Purpose |
|---|---|
| `cfg.AddEntity(name, e)` | creates an entity; returns an error if it cannot |
| `cfg.MoveEntity(m, e, x, y)` | moves the entity; returns `false` and does nothing if the destination is not free floor on the map |
| `e.NextPatrolStep(seconds)` | returns the next position of a patrol, without moving the entity; an entity without `to` stays where it is |
| `cfg.Entities.Blocks(x, y)` | tells whether an entity covers a point |
| `e.Covers(x, y, margin)` | same for one entity, enlarged by `margin` |

Collisions are up to your program: `Walkable` only looks at the map, so check `Blocks` as well before moving the camera. `MoveEntity` only checks the destination, so a long move can jump over a wall, and it ignores the camera and the other entities.

If your program also reads the keyboard, reading blocks until a key is pressed, which would freeze the entities. Read the keys in a goroutine that sends them to a channel, and `select` between that channel and the ticker. Keep moving and rendering in the same goroutine, or protect the entities with a mutex. `main.go` is a complete example.

## Layout

| Path | Content |
|---|---|
| `main.go` | demo: keyboard and movement |
| `rendu/` | the library |
| `editor/` | scene editor |
| `maps/` | maps |
| `textures/`, `pngegg.png` | images |

## Limitations

- All walls have the same height, and the map is a grid.
- The map must be surrounded by walls.
- Sprites are still images, identical from every angle.
