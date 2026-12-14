package main

import (
	"fmt"
	"strconv"
	"strings"
)

const (
	bold    = "\x1b[1m"
	dim     = "\x1b[2m"
	reverse = "\x1b[7m"
	reset   = "\x1b[0m"
)

// input asks for a line of text. It returns false if the user presses Esc.
func (t *terminal) input(title, value string) (string, bool) {
	text := []rune(value)
	for {
		t.draw([]string{bold + title + reset, "", "> " + string(text) + reverse + " " + reset, "",
			dim + "Entrée : valider   Échap : annuler" + reset})
		switch key := t.key(); key {
		case "enter":
			return strings.TrimSpace(string(text)), true
		case "esc", "ctrl-c":
			return "", false
		case "backspace":
			if len(text) > 0 {
				text = text[:len(text)-1]
			}
		default:
			if r := []rune(key); len(r) == 1 {
				text = append(text, r[0])
			}
		}
	}
}

// number asks again until the answer is a number.
func (t *terminal) number(title string, value float64) (float64, bool) {
	text := strconv.FormatFloat(value, 'f', -1, 64)
	question := title
	for {
		answer, ok := t.input(question, text)
		if !ok {
			return 0, false
		}
		n, err := strconv.ParseFloat(strings.ReplaceAll(answer, ",", "."), 64)
		if err == nil {
			return n, true
		}
		text, question = answer, title+" (un nombre est attendu)"
	}
}

// choose shows a list and returns the index of the chosen item.
func (t *terminal) choose(title string, items []string, selected int) (int, bool) {
	if len(items) == 0 {
		t.message(title, "Aucun choix disponible.")
		return 0, false
	}
	selected = max(0, min(selected, len(items)-1))
	for {
		rows, _ := t.size()
		height := max(1, rows-4)
		first := max(0, min(selected-height/2, len(items)-height))
		lines := []string{bold + title + reset, ""}
		for i := first; i < min(len(items), first+height); i++ {
			if i == selected {
				lines = append(lines, reverse+" "+items[i]+" ")
			} else {
				lines = append(lines, " "+items[i])
			}
		}
		t.draw(append(lines, "", dim+"Haut/Bas puis Entrée   Échap : annuler"+reset))
		switch t.key() {
		case "up":
			selected = (selected + len(items) - 1) % len(items)
		case "down":
			selected = (selected + 1) % len(items)
		case "enter":
			return selected, true
		case "esc", "ctrl-c":
			return 0, false
		}
	}
}

func (t *terminal) confirm(question string) bool {
	t.draw([]string{bold + question + reset, "", "o : oui     autre touche : non"})
	key := t.key()
	return key == "o" || key == "O"
}

func (t *terminal) message(title string, text ...string) {
	lines := append([]string{bold + title + reset, ""}, text...)
	t.draw(append(lines, "", dim+"Appuyez sur une touche."+reset))
	t.key()
}

func (t *terminal) failure(err error) {
	t.message("Erreur", fmt.Sprint(err))
}
