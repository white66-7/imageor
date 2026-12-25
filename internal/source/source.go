package source

import (
	"context"
	"image"
)

// Loader 是图片来源的抽象
type Loader interface {
	// Load 获取并解码图片
	Load(ctx context.Context) (image.Image, error)
	// Name 返回路径或 URL
	Name() string
}
