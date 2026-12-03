package main

import (
	"fmt"
	"os"
	"strings"
)

// Carte est une grille vue de dessus : '#' mur, '.' sol, 'T' table.
// Le nord est en haut du fichier.
type Carte []string

func ChargerCarte(chemin string) (Carte, error) {
	data, err := os.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	lignes := strings.Split(strings.TrimRight(strings.ReplaceAll(string(data), "\r", ""), "\n"), "\n")
	for y, ligne := range lignes {
		if i := strings.IndexFunc(ligne, func(r rune) bool { return !strings.ContainsRune("#.T", r) }); i >= 0 {
			return nil, fmt.Errorf("%s ligne %d : caractère inconnu %q", chemin, y+1, ligne[i:])
		}
	}
	return Carte(lignes), nil
}

// Mur indique si la case est pleine. Hors de la carte, tout est mur,
// ce qui garantit qu'un rayon finit toujours par s'arrêter.
func (c Carte) Mur(x, y int) bool {
	return y < 0 || y >= len(c) || x < 0 || x >= len(c[y]) || c[y][x] == '#'
}
