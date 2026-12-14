// Command editor builds scenes for the rendu library in the terminal.
//
//	go run ./editor              browse the scenes of the scenes folder
//	go run ./editor other        browse another folder
//	go run ./editor config.json  edit one configuration file
package main

import (
	"fmt"
	"os"
	"path/filepath"
)

type app struct {
	term *terminal
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	target := "scenes"
	if len(os.Args) > 1 {
		target = os.Args[1]
	}

	var scene *Scene
	if filepath.Ext(target) == ".json" {
		var err error
		if scene, err = loadScene(target); err != nil {
			return err
		}
	}

	term, err := openTerminal()
	if err != nil {
		return err
	}
	defer term.restore()

	a := &app{term: term}
	if scene != nil {
		a.edit(scene)
		return nil
	}
	return a.browse(target)
}
