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

	fmt.Print(rendu.Render(m, cam, 80, 24))

}
