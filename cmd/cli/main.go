package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/white66-7/imageor/internal/analyzer"
	"github.com/white66-7/imageor/internal/source"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("用法: imageor <文件路径或URL>")
		os.Exit(1)
	}

	arg := os.Args[1]

	// 根据输入类型自动选择 Loader
	var loader source.Loader
	if strings.HasPrefix(arg, "http://") || strings.HasPrefix(arg, "https://") {
		loader = source.NewURLLoader(arg)
	} else {
		loader = source.NewFileLoader(arg)
	}

	img, err := loader.Load(context.Background())
	if err != nil {
		fmt.Fprintln(os.Stderr, "加载失败:", err)
		os.Exit(1)
	}

	result := analyzer.AnalyzeTone(img)

	out, _ := json.MarshalIndent(result, "", "  ")
	fmt.Println(string(out))
}
