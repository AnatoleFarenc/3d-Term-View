package rendu

import (
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
)

type Texture struct {
	img image.Image
}

const opaqueAlpha = 128

func LoadTexture(path string) (Texture, error) {
	f, err := os.Open(path)
	if err != nil {
		return Texture{}, err
	}
	defer f.Close()

	img, err := png.Decode(f)
	if err != nil {
		return Texture{}, err
	}
	return Texture{img: trim(img)}, nil
}

func trim(img image.Image) image.Image {
	cropper, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	})
	if !ok {
		return img
	}

	var visible image.Rectangle
	size := img.Bounds()
	for y := size.Min.Y; y < size.Max.Y; y++ {
		for x := size.Min.X; x < size.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0 {
				visible = visible.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return cropper.SubImage(visible)
}

func (t Texture) ratio() float64 {
	size := t.img.Bounds()
	return float64(size.Dx()) / float64(size.Dy())
}

func (t Texture) at(u, v float64) Color {
	c, _ := t.pixel(u, v)
	return c
}

func (t Texture) pixel(u, v float64) (Color, bool) {
	size := t.img.Bounds()
	x := size.Min.X + int((u-math.Floor(u))*float64(size.Dx()))
	y := size.Min.Y + int((v-math.Floor(v))*float64(size.Dy()))
	c := color.RGBAModel.Convert(t.img.At(x, y)).(color.RGBA)
	return Color{R: c.R, G: c.G, B: c.B}, c.A >= opaqueAlpha
}
