package samples

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// LoadError 描述加载输入文件时的错误。
type LoadError struct {
	Path  string
	Cause error
}

func (e *LoadError) Error() string {
	return fmt.Sprintf("load %s: %v", e.Path, e.Cause)
}

func (e *LoadError) Unwrap() error {
	return e.Cause
}

// LoadFile 从磁盘读取并解析输入 JSON。
// 文件不存在、JSON 非法、顶点缺失都会返回带路径的错误。
func LoadFile(path string) (*Input, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &LoadError{Path: path, Cause: err}
	}
	in, err := parse(data)
	if err != nil {
		return nil, &LoadError{Path: path, Cause: err}
	}
	return in, nil
}

// LoadBytes 从字节解析输入 JSON（供测试与管道使用）。
func LoadBytes(data []byte) (*Input, error) {
	in, err := parse(data)
	return in, flattenLoadErr(err)
}

// parse 做基础字段检查后反序列化。
func parse(data []byte) (*Input, error) {
	if len(strings.TrimSpace(string(data))) == 0 {
		return nil, fmt.Errorf("输入为空（没有 JSON 内容）")
	}
	var in Input
	if err := json.Unmarshal(data, &in); err != nil {
		return nil, fmt.Errorf("JSON 解析失败: %w", err)
	}
	if len(in.BodyA.Vertices) == 0 {
		return nil, fmt.Errorf("缺少 body_a.vertices（至少 3 个顶点）")
	}
	if len(in.BodyB.Vertices) == 0 {
		return nil, fmt.Errorf("缺少 body_b.vertices（至少 3 个顶点）")
	}
	return &in, nil
}

// ResolvePath 处理相对路径：优先相对当前目录，其次相对仓库 example/。
// 仅当调用方希望从工作目录定位 example 文件时使用。
func ResolvePath(path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	if _, err := os.Stat(path); err == nil {
		return path
	}
	candidates := []string{
		filepath.Join("example", path),
		filepath.Join(path),
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	return path
}
