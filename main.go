package main

import (
	"fmt"
	"rend3d/rendu"
)

func main(){
	test, _ := rendu.LoadMap("maps/donjon.txt")
	for _, line := range test{
		fmt.Println(line)
	}
}