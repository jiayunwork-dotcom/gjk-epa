package geom

import "fmt"

// formatVec 是 Vector2 的文本格式；零向量显示为 (0,0)。
func formatVec(v Vector2) string {
	return fmt.Sprintf("(%g, %g)", v.X, v.Y)
}
