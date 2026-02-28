// 脚本：移除 swag 生成的 docs/docs.go 中与当前 swag 包不兼容的 LeftDelim/RightDelim 字段。
// 运行：go run ./scripts/fix_docs.go（需在项目根目录执行，或由 go generate 调用）
package main

import (
	"os"
	"path/filepath"
	"strings"
)

func main() {
	path := "docs/docs.go"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	// 支持从任意子目录执行
	if _, err := os.Stat(path); os.IsNotExist(err) {
		path = filepath.Join("..", path)
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return
	}
	data, err := os.ReadFile(path)
	if err != nil {
		os.Exit(1)
	}
	lines := strings.Split(string(data), "\n")
	var out []string
	for _, line := range lines {
		if strings.Contains(line, "LeftDelim") || strings.Contains(line, "RightDelim") {
			continue
		}
		out = append(out, line)
	}
	_ = os.WriteFile(path, []byte(strings.Join(out, "\n")), 0644)
}
