package source

import (
	"context"
	"fmt"
	"image"
	"os"

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/webp"
)

type FileLoader struct {
	Path string
}

func NewFileLoader(path string) *FileLoader {
	return &FileLoader{Path: path}
}

func (f *FileLoader) Load(ctx context.Context) (image.Image, error) {
	file, err := os.Open(f.Path)
	if err != nil {
		return nil, fmt.Errorf("打开文件 %s: %w", f.Path, err)
	}
	defer file.Close()

	img, err := imaging.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("解码 %s: %w", f.Path, err)
	}
	return img, nil
}

func (f *FileLoader) Name() string {
	return f.Path
}
