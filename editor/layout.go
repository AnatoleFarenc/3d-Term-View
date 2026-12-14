package main

import (
	"strings"
	"unicode/utf8"
)

const (
	cyan   = "\x1b[36m"
	yellow = "\x1b[1;33m"
	gray   = "\x1b[90m"
)

// visibleLen counts the characters of a line, without the color codes.
func visibleLen(line string) int {
	n, escape := 0, false
	for _, r := range line {
		switch {
		case escape:
			escape = r != 'm'
		case r == 0x1b:
			escape = true
		default:
			n++
		}
	}
	return n
}

// pad cuts or completes a line so that it takes exactly width columns.
func pad(line string, width int) string {
	line = clip(line, width)
	return line + reset + strings.Repeat(" ", max(0, width-visibleLen(line)))
}

// box frames the content in a panel of width columns and height lines.
func box(title string, content []string, width, height int) []string {
	inner := max(0, width-4)
	title = clip(" "+title+" ", max(0, width-3))
	lines := []string{gray + "╭─" + reset + bold + cyan + title + reset +
		gray + strings.Repeat("─", max(0, width-3-utf8.RuneCountInString(title))) + "╮" + reset}
	for i := range max(0, height-2) {
		text := ""
		if i < len(content) {
			text = content[i]
		}
		lines = append(lines, gray+"│ "+reset+pad(text, inner)+gray+" │"+reset)
	}
	return append(lines, gray+"╰"+strings.Repeat("─", max(0, width-2))+"╯"+reset)
}

// beside puts two panels of the same height next to each other.
func beside(left, right []string) []string {
	lines := make([]string, len(left))
	for i := range left {
		lines[i] = left[i]
		if i < len(right) {
			lines[i] += right[i]
		}
	}
	return lines
}

// keyGroup is a column of the help: a title, then keys and what they do.
type keyGroup struct {
	title string
	keys  [][2]string
}

// keyColumns lays the groups side by side, on several rows if they do not fit.
func keyColumns(groups []keyGroup, width int) []string {
	const columnWidth = 19
	perRow := max(1, min(len(groups), width/columnWidth))
	each := width / perRow

	var lines []string
	for first := 0; first < len(groups); first += perRow {
		row := groups[first:min(first+perRow, len(groups))]
		height := 0
		for _, g := range row {
			height = max(height, len(g.keys)+1)
		}
		for i := range height {
			line := ""
			for _, g := range row {
				text := ""
				switch {
				case i == 0:
					text = bold + g.title + reset
				case i <= len(g.keys):
					text = yellow + pad(g.keys[i-1][0], 7) + reset + g.keys[i-1][1]
				}
				line += pad(text, each-1) + " "
			}
			lines = append(lines, line)
		}
	}
	return lines
}

// screen builds a full page: panels above, the help at the bottom. The body
// function receives the height left for the panels.
func screen(rows, cols int, groups []keyGroup, body func(height int) []string) []string {
	help := keyColumns(groups, cols-4)
	helpHeight := min(len(help)+2, max(3, rows-8))
	lines := body(max(3, rows-helpHeight))
	return append(lines, box("Touches", help, cols, helpHeight)...)
}
