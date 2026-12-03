package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// Les images du parcours, de la salle sud vers la salle nord.
var vues = []Vue{
	{"Salle sud, face au couloir", 4.5, 11.5, 'N'},
	{"Entrée du couloir", 4.5, 9.5, 'N'},
	{"Couloir, partie 1", 4.5, 8.5, 'N'},
	{"Couloir, partie 2", 4.5, 7.5, 'N'},
	{"Couloir, partie 3", 4.5, 6.5, 'N'},
	{"Entrée de la salle nord", 4.5, 5.5, 'N'},
	{"Salle nord, on avance", 4.5, 4.5, 'N'},
	{"Salle nord, tourné vers la droite", 3.5, 2.5, 'E'},
	{"Salle nord, retour vers le couloir", 4.5, 1.5, 'S'},
}

func main() {
	largeur := flag.Int("largeur", 120, "largeur en pixels (= colonnes du terminal)")
	hauteur := flag.Int("hauteur", 72, "hauteur en pixels (= 2 x lignes du terminal)")
	flag.Parse()
	if *largeur < 20 || *largeur > 1000 || *hauteur < 20 || *hauteur > 1000 {
		quitter(fmt.Errorf("largeur et hauteur doivent être entre 20 et 1000"))
	}

	carte, err := ChargerCarte("maps/donjon.txt")
	if err != nil {
		quitter(err)
	}
	images, err := ChargerImages()
	if err != nil {
		quitter(err)
	}

	restaurer, err := modeTouches()
	if err != nil {
		quitter(fmt.Errorf("terminal interactif requis : %w", err))
	}
	defer restaurer()

	clavier := bufio.NewReader(os.Stdin)
	n := 1
	fmt.Print("\x1b[2J") // efface le terminal
	for {
		// \x1b[H replace le curseur en haut : on redessine par-dessus, sans clignotement.
		fmt.Print("\x1b[H", EnTexte(Rendre(carte, images, vues[n-1], *largeur, *hauteur&^1)))
		fmt.Printf("Image %d/%d : %s\x1b[K\nFlèches = défiler, 1-9 = aller à, q = quitter\x1b[K", n, len(vues), vues[n-1].Nom)

		touche, err := clavier.ReadByte()
		if err != nil {
			return
		}
		// Une flèche envoie 3 octets : ESC, '[' (ou 'O'), puis A, B, C ou D.
		if touche == 0x1b {
			clavier.ReadByte()
			fin, _ := clavier.ReadByte()
			switch fin {
			case 'A', 'C': // haut, droite
				n = n%len(vues) + 1
			case 'B', 'D': // bas, gauche
				n = (n+len(vues)-2)%len(vues) + 1
			}
			continue
		}
		switch {
		case touche == 'q' || touche == 3: // 3 = Ctrl+C
			fmt.Println()
			return
		case touche >= '1' && touche <= '9' && int(touche-'0') <= len(vues):
			n = int(touche - '0')
		}
	}
}

// modeTouches fait lire le clavier touche par touche, sans écho, et renvoie
// la fonction qui remet le terminal dans son état initial.
// shortcut: passe par la commande stty (Linux, macOS) ; utiliser golang.org/x/term pour Windows.
func modeTouches() (func(), error) {
	stty := func(args ...string) ([]byte, error) {
		cmd := exec.Command("stty", args...)
		cmd.Stdin = os.Stdin
		return cmd.Output()
	}
	etat, err := stty("-g")
	if err != nil {
		return nil, err
	}
	// -isig : Ctrl+C arrive comme une touche, pour toujours restaurer le terminal.
	if _, err := stty("-icanon", "-echo", "-isig", "min", "1"); err != nil {
		return nil, err
	}
	return func() { stty(strings.TrimSpace(string(etat))) }, nil
}

func quitter(err error) {
	fmt.Fprintln(os.Stderr, "Erreur :", err)
	os.Exit(1)
}
