package main

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"unicode/utf8"
)

type terminal struct {
	keys    chan string
	restore func()
}

func stty(args ...string) ([]byte, error) {
	cmd := exec.Command("stty", args...)
	cmd.Stdin = os.Stdin
	return cmd.Output()
}

func openTerminal() (*terminal, error) {
	state, err := stty("-g")
	if err != nil {
		return nil, fmt.Errorf("interactive terminal required: %w", err)
	}
	if _, err := stty("-icanon", "-echo", "-isig", "-ixon", "min", "1"); err != nil {
		return nil, err
	}
	fmt.Print("\x1b[?1049h\x1b[?25l") // alternate screen, hidden cursor
	t := &terminal{keys: make(chan string)}
	t.restore = func() {
		fmt.Print("\x1b[0m\x1b[?25h\x1b[?1049l")
		stty(strings.TrimSpace(string(state)))
	}
	go t.read()
	return t, nil
}

func (t *terminal) read() {
	buf := make([]byte, 256)
	for {
		n, err := os.Stdin.Read(buf)
		if err != nil {
			close(t.keys)
			return
		}
		for _, key := range parseKeys(buf[:n]) {
			t.keys <- key
		}
	}
}

// key waits for the next key. A closed keyboard reads as Ctrl+C.
func (t *terminal) key() string {
	if key, ok := <-t.keys; ok {
		return key
	}
	return "ctrl-c"
}

// parseKeys names the keys of one read: "up", "enter", "esc"... or the character typed.
func parseKeys(data []byte) []string {
	var keys []string
	for i := 0; i < len(data); {
		switch b := data[i]; {
		case b == 0x1b:
			if i+1 >= len(data) || (data[i+1] != '[' && data[i+1] != 'O') {
				keys = append(keys, "esc")
				i++
				continue
			}
			end := i + 2
			for end < len(data) && (data[end] < 0x40 || data[end] > 0x7e) {
				end++
			}
			if end < len(data) {
				if name := map[byte]string{'A': "up", 'B': "down", 'C': "right", 'D': "left"}[data[end]]; name != "" {
					keys = append(keys, name)
				}
			}
			i = end + 1
			continue
		case b == '\r' || b == '\n':
			keys = append(keys, "enter")
		case b == 127 || b == 8:
			keys = append(keys, "backspace")
		case b == '\t':
			keys = append(keys, "tab")
		case b == 3:
			keys = append(keys, "ctrl-c")
		case b < 32:
		default:
			r, size := utf8.DecodeRune(data[i:])
			keys = append(keys, string(r))
			i += size
			continue
		}
		i++
	}
	return keys
}

// size returns the number of lines and columns of the terminal.
func (t *terminal) size() (int, int) {
	rows, cols := 24, 80
	if out, err := stty("size"); err == nil {
		fmt.Sscan(string(out), &rows, &cols)
	}
	return rows, cols
}

// draw replaces the screen content, cutting what does not fit.
func (t *terminal) draw(lines []string) {
	rows, cols := t.size()
	if len(lines) > rows {
		lines = lines[:rows]
	}
	var b strings.Builder
	b.WriteString("\x1b[H")
	for i, line := range lines {
		if i > 0 {
			b.WriteString("\r\n")
		}
		b.WriteString(clip(line, cols))
		b.WriteString("\x1b[0m\x1b[K")
	}
	b.WriteString("\x1b[J")
	fmt.Print(b.String())
}

// clip keeps at most width visible characters, without counting color codes.
func clip(line string, width int) string {
	visible, escape := 0, false
	for i, r := range line {
		switch {
		case escape:
			escape = r != 'm'
		case r == 0x1b:
			escape = true
		default:
			if visible == width {
				return line[:i]
			}
			visible++
		}
	}
	return line
}
