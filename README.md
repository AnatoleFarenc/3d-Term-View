# 3d-Term-View

A small 3D rendering library for the terminal, written in Go using only the standard library. It renders a first-person view of a map described in a text file. Import the `rendu` package in your own program, or run the included demo.

- Raycasting with the DDA algorithm
- Textured walls, floor and ceiling, darkened with distance
- Objects drawn as sprites that always face the camera
- Entities: sprites with a free position that can move
- 24-bit color output using the `▀` character (2 pixels per character)
- Map, textures and settings defined in a JSON file

## Requirements

- Go 1.27.4 or later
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
| `q` | quit |

## Screen size

The image size is set with `screen` in `config.json`. `width` is a number of terminal columns and `height` a number of terminal lines. The demo needs one extra line for the help text.

| Size | Setting | Terminal needed | Use |
|---|---|---|---|
| Small | `"screen": { "width": 80, "height": 24 }` | 80 × 25 | standard terminal window, coarse image |
| Medium | `"screen": { "width": 160, "height": 48 }` | 160 × 49 | good balance between detail and comfort |
| Large (default) | `"screen": { "width": 320, "height": 96 }` | 320 × 97 | most detailed, requires zooming out |

These three sizes keep the same proportions.

### Zooming out

A terminal does not usually show 320 columns at its normal font size. Zooming out makes the characters smaller, so more of them fit in the window. Do it **before** starting the demo, with the window maximized.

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

An entity is a sprite that is not tied to a map cell, for example an enemy or a moving obstacle. Each one has a unique name:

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

Entities are drawn by `Render` and can be found by name:

```go
if table, ok := cfg.Entities["table"]; ok {
	cfg.MoveEntity(m, table, 3.5, 5.5) // false if the map does not allow it
}
```

`MoveEntity` only checks the destination, so it can jump over a wall. `cfg.Entities.Blocks(x, y)` tells whether an entity covers a point; `Walkable` only looks at the map. `e.NextPatrolStep(seconds)` returns the next position of a patrol, to pass to `MoveEntity`.

## Layout

| Path | Content |
|---|---|
| `main.go` | demo: keyboard and movement |
| `rendu/` | the library |
| `maps/` | maps |
| `textures/`, `pngegg.png` | images |

## Limitations

- All walls have the same height, and the map is a grid.
- The map must be surrounded by walls.
- Sprites are still images, identical from every angle.
