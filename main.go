package main

import (
	"fmt"
	"math"
	"rend3d/rendu"
)

func main() {
	m, err := rendu.LoadMap("maps/donjon.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	for _, line := range m {
		fmt.Println(line)
	}

	cam := rendu.CamPos{X: 4.5, Y: 3.5, Angle: math.Pi / 2}

	var tex rendu.Textures
	if tex.Wall, err = rendu.LoadTexture("textures/mur.png"); err != nil {
		fmt.Println(err)
		return
	}
	if tex.Floor, err = rendu.LoadTexture("textures/sol.png"); err != nil {
		fmt.Println(err)
		return
	}
	if tex.Ceiling, err = rendu.LoadTexture("textures/plafond.png"); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Print(rendu.Render(m, cam, tex, 320, 96))

}
