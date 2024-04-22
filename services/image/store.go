package image

import (
	"context"
	"image"
	"math/rand"
)

const RandomLength = 10

var alphaNumerics = []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")

func RandomAlphaNumeric(l int) string {
	var str string
	for i := 0; i < l; i++ {
		str += string(alphaNumerics[rand.Intn(len(alphaNumerics))]) //#nosec G404 -- random image name, unknown to users
	}
	return str
}

type Store interface {
	Write(ctx context.Context, img image.Image) (string, error)
	Read(ctx context.Context, filepath string) (image.Image, error)
	Delete(ctx context.Context, filepath string) error
}
