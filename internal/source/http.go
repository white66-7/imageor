package source

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/disintegration/imaging"
	_ "golang.org/x/image/webp"
)

type URLLoader struct {
	URL      string
	Client   *http.Client
	MaxBytes int64
}

func NewURLLoader(rawURL string) *URLLoader {
	return &URLLoader{
		URL:      rawURL,
		Client:   &http.Client{Timeout: 10 * time.Second},
		MaxBytes: 20 << 20, // 20MB
	}
}

func (u *URLLoader) Load(ctx context.Context) (image.Image, error) {
	parsed, err := url.ParseRequestURI(u.URL)
	if err != nil {
		return nil, fmt.Errorf("URL 非法: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, fmt.Errorf("只允许 http/https: %s", parsed.Scheme)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.URL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	resp, err := u.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	// 限制读取大小
	data, err := io.ReadAll(io.LimitReader(resp.Body, u.MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > u.MaxBytes {
		return nil, fmt.Errorf("图片超过 %d MB 上限", u.MaxBytes>>20)
	}

	// 图片
	if mime := http.DetectContentType(data); !strings.HasPrefix(mime, "image/") {
		return nil, fmt.Errorf("非图片内容: %s", mime)
	}

	return imaging.Decode(bytes.NewReader(data))
}

func (u *URLLoader) Name() string {
	return u.URL
}
