package main

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

// Ouverture du champ de vision (0.75 donne environ 74 degrés).
const champ = 0.75

// Vue est la position et l'orientation du joueur.
type Vue struct {
	Nom  string
	X, Y float64 // en cases ; .5 = centre de la case
	Dir  byte    // 'N', 'E', 'S' ou 'O'
}

type Images struct {
	Mur, Sol, Plafond, Table image.Image
}

func chargerPNG(chemin string) (image.Image, error) {
	f, err := os.Open(chemin)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func ChargerImages() (img Images, err error) {
	for chemin, dest := range map[string]*image.Image{
		"textures/mur.png":     &img.Mur,
		"textures/sol.png":     &img.Sol,
		"textures/plafond.png": &img.Plafond,
		"sprites/table.png":    &img.Table,
	} {
		if *dest, err = chargerPNG(chemin); err != nil {
			return img, err
		}
	}
	return img, nil
}

// lire renvoie le pixel de la texture ; u et v vont de 0 à 1.
func lire(t image.Image, u, v float64) color.RGBA {
	b := t.Bounds()
	x := b.Min.X + min(int(u*float64(b.Dx())), b.Dx()-1)
	y := b.Min.Y + min(int(v*float64(b.Dy())), b.Dy()-1)
	return color.RGBAModel.Convert(t.At(x, y)).(color.RGBA)
}

// ombre assombrit une couleur avec la distance.
func ombre(c color.RGBA, dist, force float64) color.RGBA {
	k := force / (1 + 0.04*dist*dist)
	return color.RGBA{uint8(float64(c.R) * k), uint8(float64(c.G) * k), uint8(float64(c.B) * k), 255}
}

func frac(v float64) float64 { return v - math.Floor(v) }

// Rendre dessine ce que le joueur voit, dans une image de l x h pixels.
func Rendre(c Carte, img Images, vue Vue, l, h int) *image.RGBA {
	ecran := image.NewRGBA(image.Rect(0, 0, l, h))
	dir := map[byte][2]float64{'N': {0, -1}, 'E': {1, 0}, 'S': {0, 1}, 'O': {-1, 0}}[vue.Dir]
	dx, dy := dir[0], dir[1]
	px, py := -dy, dx // vecteur vers la droite du joueur

	focale := float64(l) / 2 / champ
	horizon := float64(h) / 2
	profondeur := make([]float64, l) // distance du mur de chaque colonne

	for x := range l {
		// Direction du rayon de cette colonne.
		cam := (2*(float64(x)+0.5)/float64(l) - 1) * champ
		rx, ry := dx+px*cam, dy+py*cam

		// 1. Sol et plafond : à chaque ligne correspond une distance.
		for y := range h {
			ecart := float64(y) + 0.5 - horizon
			dist := 0.5 * focale / math.Abs(ecart)
			tex := img.Sol
			if ecart < 0 {
				tex = img.Plafond
			}
			couleur := lire(tex, frac(vue.X+rx*dist), frac(vue.Y+ry*dist))
			ecran.SetRGBA(x, y, ombre(couleur, dist, 1))
		}

		// 2. Mur : le rayon avance de case en case (algorithme DDA).
		mx, my := int(math.Floor(vue.X)), int(math.Floor(vue.Y))
		deltaX, deltaY := math.Abs(1/rx), math.Abs(1/ry)
		pasX, pasY := 1, 1
		bordX := (float64(mx+1) - vue.X) * deltaX
		bordY := (float64(my+1) - vue.Y) * deltaY
		if rx < 0 {
			pasX, bordX = -1, (vue.X-float64(mx))*deltaX
		}
		if ry < 0 {
			pasY, bordY = -1, (vue.Y-float64(my))*deltaY
		}
		var dist, u, force float64
		for {
			vertical := bordX < bordY
			if vertical {
				dist, bordX, mx = bordX, bordX+deltaX, mx+pasX
			} else {
				dist, bordY, my = bordY, bordY+deltaY, my+pasY
			}
			if c.Mur(mx, my) {
				if vertical {
					u, force = frac(vue.Y+ry*dist), 0.7 // faces est/ouest plus sombres
				} else {
					u, force = frac(vue.X+rx*dist), 1
				}
				break
			}
		}
		profondeur[x] = dist

		hauteur := focale / dist
		haut := horizon - hauteur/2
		for y := max(0, int(math.Ceil(haut-0.5))); y < h && float64(y)+0.5 < haut+hauteur; y++ {
			v := (float64(y) + 0.5 - haut) / hauteur
			ecran.SetRGBA(x, y, ombre(lire(img.Mur, u, v), dist, force))
		}
	}

	// 3. Objets : des images posées au sol, toujours face au joueur.
	// shortcut: pas de tri par distance, à ajouter dès que deux objets peuvent se recouvrir.
	for my, ligne := range c {
		for mx, caseCarte := range ligne {
			if caseCarte != 'T' {
				continue
			}
			ox, oy := float64(mx)+0.5-vue.X, float64(my)+0.5-vue.Y
			dist := ox*dx + oy*dy // distance devant le joueur
			if dist < 0.2 {
				continue
			}
			taille := focale / dist // une case de large et de haut
			gauche := float64(l)/2 + (ox*px+oy*py)*focale/dist - taille/2
			haut := horizon - taille/2
			for x := max(0, int(gauche)); x < l && float64(x) < gauche+taille; x++ {
				u := (float64(x) + 0.5 - gauche) / taille
				if dist >= profondeur[x] || u < 0 || u >= 1 {
					continue // caché par un mur, ou hors de l'image
				}
				for y := max(0, int(haut)); y < h && float64(y) < haut+taille; y++ {
					v := (float64(y) + 0.5 - haut) / taille
					if v < 0 || v >= 1 {
						continue
					}
					if couleur := lire(img.Table, u, v); couleur.A > 127 {
						ecran.SetRGBA(x, y, ombre(couleur, dist, 1))
					}
				}
			}
		}
	}
	return ecran
}
