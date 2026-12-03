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

type Textures struct {
	Wall, Floor, Ceiling Texture
}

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
	return Texture{img: img}, nil
}

func (t Texture) at(u, v float64) Color {
	size := t.img.Bounds()
	x := size.Min.X + int((u-math.Floor(u))*float64(size.Dx()))
	y := size.Min.Y + int((v-math.Floor(v))*float64(size.Dy()))
	c := color.RGBAModel.Convert(t.img.At(x, y)).(color.RGBA)
	return Color{R: c.R, G: c.G, B: c.B}
}
