package main

import (
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"github.com/AnatoleFarenc/3d-Term-View/rendu"
)

func TestImportImage(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "my chest.jpg")
	f, err := os.Create(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := jpeg.Encode(f, image.NewRGBA(image.Rect(0, 0, 4, 4)), nil); err != nil {
		t.Fatal(err)
	}
	f.Close()

	folder := filepath.Join(root, "sprites")
	target, err := importImage("'"+source+"' ", folder)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := rendu.LoadTexture(target); err != nil {
		t.Errorf("not readable by the library: %v", err)
	}
	if _, err := importImage(source, folder); err == nil {
		t.Error("an existing image was replaced")
	}
}
