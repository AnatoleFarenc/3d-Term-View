package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRendu(t *testing.T) {
	carte, err := ChargerCarte("maps/donjon.txt")
	if err != nil {
		t.Fatal(err)
	}
	img, err := ChargerImages()
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vues {
		if carte.Mur(int(v.X), int(v.Y)) {
			t.Errorf("%s : le joueur est dans un mur", v.Nom)
		}
		texte := EnTexte(Rendre(carte, img, v, 80, 48))
		if strings.Count(texte, "▀") != 80*24 {
			t.Errorf("%s : taille d'image incorrecte", v.Nom)
		}
	}

	// La table doit changer l'image quand on la regarde, pas à travers un mur.
	sansTable := append(Carte(nil), carte...)
	sansTable[2] = strings.ReplaceAll(sansTable[2], "T", ".")
	pareil := func(v Vue) bool {
		return bytes.Equal(Rendre(carte, img, v, 80, 48).Pix, Rendre(sansTable, img, v, 80, 48).Pix)
	}
	if pareil(vues[7]) {
		t.Error("la table n'est pas visible alors qu'on la regarde")
	}
	if !pareil(vues[0]) || !pareil(vues[2]) {
		t.Error("la table apparaît depuis la salle sud")
	}
}
