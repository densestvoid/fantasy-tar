package image

import (
	"context"
	"image"
	"image/jpeg"
	"os"
	"path"
	"path/filepath"
)

type LocalStore struct {
	directory string
}

func NewLocalStore(directory string) *LocalStore {
	return &LocalStore{directory: directory}
}

const LINUX_PERMISSIONS = 0664

func (s *LocalStore) Write(ctx context.Context, img image.Image) (string, error) {
	filename := RandomAlphaNumeric(RandomLength)
	file, err := os.OpenFile(filepath.Clean(path.Join(s.directory, filename)), os.O_CREATE|os.O_WRONLY, LINUX_PERMISSIONS)
	if err != nil {
		return "", err
	}
	defer file.Close()

	if err := jpeg.Encode(file, img, nil); err != nil {
		return "", err
	}

	return filename, nil
}

func (s *LocalStore) Read(ctx context.Context, filename string) (image.Image, error) {
	fpath := filepath.Clean(path.Join(s.directory, filename))
	file, err := os.OpenFile(fpath, os.O_RDONLY, os.ModeType)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return jpeg.Decode(file)
}

func (s *LocalStore) Delete(ctx context.Context, filename string) error {
	fpath := filepath.Clean(path.Join(s.directory, filename))
	return os.Remove(fpath)
}
