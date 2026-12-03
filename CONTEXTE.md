# Contexte du projet : rendu 3D de cartes dans le terminal (Go)

État au 3 décembre 2026.

## Pour reprendre dans une nouvelle session

Dire à l'assistant : « Lis CONTEXTE.md, puis aide-moi à continuer. »

## Consignes pour l'assistant

- Répondre en français.
- Je code **moi-même** pour apprendre Go (je n'ai vu que les bases). Expliquer, donner des étapes et des indices. Ne pas modifier mon code ni écrire la solution sans que je le demande.
- Périmètre : **uniquement le moteur de rendu**. Ne pas commencer le MUD.

## Objectif

Un lecteur de carte qui affiche en 3D (vue à la première personne), dans le terminal, une carte décrite dans un fichier texte 2D : couloirs, salles, objets.

Je dois par ailleurs travailler sur un MUD en CLI, qui est un projet de groupe. Le rendu n'est pas demandé dans ce projet : c'est une brique personnelle, réutilisable, que je pourrai y intégrer plus tard et publier sur mon git.

## Choix techniques retenus

- **Affichage :** demi-blocs `▀` en couleurs 24 bits (2 pixels par caractère, couleur du texte en haut, du fond en bas), style micro-ordinateur des années 80.
- **Murs :** raycasting avec algorithme DDA, textures PNG, ombrage selon la distance.
- **Objets :** sprites PNG toujours face au joueur (pas de convertisseur 3D).
- **Dépendances :** bibliothèque standard uniquement.
- **Architecture :** package `rendu` (la brique) et `main.go` (programme de démonstration). `rendu` reçoit une carte et une position et renvoie une image ou du texte ; il ne lit pas le clavier, n'affiche rien et ne quitte pas le programme.
- **Carte :** `#` mur, `.` sol, `T` table, nord en haut du fichier.

## Structure

```
go.mod          module rend3d (Go 1.27.4)
main.go         démo
rendu/map.go    mon code : lecture de la carte
maps/donjon.txt 2 salles reliées par un couloir, table dans la salle nord
Old/            démo complète écrite par l'assistant, à garder comme référence
pngegg.png      image ajoutée par moi, pas encore utilisée
```

`Old/` est un module séparé qui fonctionne : `cd Old && go run .` (flèches pour défiler entre 9 vues, `q` pour quitter). À lancer dans un terminal d'au moins 120 x 39, sous Linux, WSL ou macOS (la lecture des touches utilise `stty`).

## Où j'en suis

- `rendu.LoadMap(chemin) (Map, error)` est écrite : elle lit le fichier et refuse les caractères inconnus. `type Map []string`.
- `main.go` charge la carte et l'affiche vue de dessus. Ça compile et ça marche.
- Je viens de me faire expliquer les fonctions de `strings` (`ReplaceAll`, `TrimRight`, `Split`, `IndexFunc`, `ContainsRune`).
- Déjà vu : package et module, `:=` et `=`, majuscule = visible hors du package, lecture des erreurs du compilateur.

## À faire tout de suite

- [ ] Dans `main.go`, ne plus ignorer l'erreur (`test, _`) : la tester, l'afficher et faire `return`.
- [ ] Tester avec un fichier absent et avec un `X` dans la carte.
- [ ] Lancer `go fmt ./...`.
- [ ] Corriger la faute `unknow` en `unknown` dans le message d'erreur.

## Plan

1. Lire la carte (presque terminé)
2. Raycasting en noir et blanc, renvoyé sous forme de `string`
3. Demi-blocs et couleurs
4. Textures, sol, objets
5. Nettoyer l'API publique, écrire un README, publier

## Commandes utiles

| Commande | Effet |
|---|---|
| `go run .` | compiler et exécuter |
| `go build` | créer l'exécutable |
| `go fmt ./...` | formater |
| `go vet ./...` | signaler les erreurs probables |
| `go test ./...` | lancer les tests |

## Pour la publication

- Pas encore de dépôt git.
- Pour que le package soit importable ailleurs, renommer le module en `github.com/<pseudo>/<depot>` et adapter les imports.
- Mettre l'exécutable `rend3d` dans `.gitignore`, ainsi que `Old/` si je ne publie que mon code.
- Vérifier la licence de `pngegg.png` avant de la publier.
