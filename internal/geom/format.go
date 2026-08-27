package geom

import "fmt"

func formatVec(v Vector2) string {
	return fmt.Sprintf("(%g, %g)", v.X, v.Y)
}
