package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// importImage copies a PNG, JPEG or GIF file into the folder, as a PNG, which
// is the only format of the library. It returns the path of the copy and never
// replaces an existing file.
func importImage(source, folder string) (string, error) {
	// A file dropped on a terminal comes quoted or with escaped spaces.
	source = strings.TrimSpace(source)
	if len(source) > 1 && (source[0] == '\'' || source[0] == '"') && source[len(source)-1] == source[0] {
		source = source[1 : len(source)-1]
	} else {
		source = strings.ReplaceAll(source, `\ `, " ")
	}
	if rest, ok := strings.CutPrefix(source, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		source = filepath.Join(home, rest)
	}

	in, err := os.Open(source)
	if err != nil {
		return "", err
	}
	defer in.Close()
	img, _, err := image.Decode(in)
	if err != nil {
		return "", fmt.Errorf("%s : image PNG, JPEG ou GIF attendue (%w)", source, err)
	}
	var data bytes.Buffer
	if err := png.Encode(&data, img); err != nil {
		return "", err
	}

	if err := os.MkdirAll(folder, 0o755); err != nil {
		return "", err
	}
	name := strings.TrimSuffix(filepath.Base(source), filepath.Ext(source))
	target := filepath.Join(folder, name+".png")
	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return "", err
	}
	_, err = out.Write(data.Bytes())
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	return target, err
}
