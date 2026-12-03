package main

import (
	"fmt"
	"image"
	"strings"
)

// EnTexte convertit une image en texte : chaque caractère '▀' porte
// 2 pixels, celui du haut (couleur du texte) et celui du bas (fond).
func EnTexte(img *image.RGBA) string {
	var s strings.Builder
	b := img.Bounds()
	for y := b.Min.Y; y+1 < b.Max.Y; y += 2 {
		var avantHaut, avantBas string
		for x := b.Min.X; x < b.Max.X; x++ {
			h, l := img.RGBAAt(x, y), img.RGBAAt(x, y+1)
			haut := fmt.Sprintf("\x1b[38;2;%d;%d;%dm", h.R, h.G, h.B)
			bas := fmt.Sprintf("\x1b[48;2;%d;%d;%dm", l.R, l.G, l.B)
			// On ne renvoie un code couleur que s'il change.
			if haut != avantHaut {
				s.WriteString(haut)
				avantHaut = haut
			}
			if bas != avantBas {
				s.WriteString(bas)
				avantBas = bas
			}
			s.WriteRune('▀')
		}
		s.WriteString("\x1b[0m\n")
	}
	return s.String()
}
