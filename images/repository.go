package images

import (
	"context"
	"database/sql"
	"image"
	"image/jpeg"
	"math/rand"
	"os"
	"path"
	"path/filepath"

	"github.com/google/uuid"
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

type Repository struct {
	directory string
	db        *sql.DB
}

func NewRepository(directory string, db *sql.DB) *Repository {
	return &Repository{directory, db}
}

func (r *Repository) Create(ctx context.Context, teamID uuid.UUID, img image.Image) (uuid.UUID, error) {
	fpath := path.Join(r.directory, RandomAlphaNumeric(RandomLength))
	file, err := os.OpenFile(filepath.Clean(fpath), os.O_CREATE|os.O_WRONLY, os.ModeType)
	if err != nil {
		return uuid.Nil, err
	}
	defer file.Close()

	if err := jpeg.Encode(file, img, nil); err != nil {
		return uuid.Nil, err
	}

	row := r.db.QueryRowContext(ctx, `
		INSERT INTO team_images (id, team_id, filepath)
		VALUES (uuid_generate_v4(), $1, $2)
		RETURNING id
	`, teamID, fpath)
	if err := row.Err(); err != nil {
		return uuid.Nil, err
	}

	var imgID uuid.UUID
	if err := row.Scan(&imgID); err != nil {
		return uuid.Nil, err
	}

	return imgID, nil
}

func (r *Repository) Get(ctx context.Context, teamID uuid.UUID) (image.Image, error) {
	row := r.db.QueryRowContext(ctx, `
		SELECT filepath
		FROM team_images
		WHERE team_id = $1
	`, teamID)
	if err := row.Err(); err != nil {
		return nil, err
	}

	var fpath string
	if err := row.Scan(&fpath); err != nil {
		return nil, err
	}

	file, err := os.OpenFile(filepath.Clean(fpath), os.O_RDONLY, os.ModeType)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return jpeg.Decode(file)
}
