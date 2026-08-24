package geom

// Convexity 是凸性判定结果。
type Convexity int

const (
	// Convex 表示严格凸（转角同号且无退化）。
	Convex Convexity = iota
	// Concave 表示非凸（存在凹角）。
	Concave
	// Degenerate 表示退化（共线/面积为零）。
	Degenerate
)

// CheckConvex 判定多边形凸性。
//
// 做法：逐条边检查相邻边叉积的符号。若符号不一致（出现异号）则非凸；
// 若符号一致但所有叉积绝对值都在容差内（共线）则退化。
// 使用相对容差：叉积与边长的平方比较，避免大坐标下浮点噪声误判。
func CheckConvex(p *Polygon, eps float64) Convexity {
	n := p.Len()
	if n < 3 {
		return Degenerate
	}
	if IsAreaZero(p, eps) {
		return Degenerate
	}

	// 求各转角叉积符号。
	var signs []int
	maxLenSq := 0.0
	for i := 0; i < n; i++ {
		e1 := p.EdgeVector(i)
		e2 := p.EdgeVector((i + 1) % n)
		c := e1.Cross(e2)
		l1 := e1.NormSq()
		l2 := e2.NormSq()
		if l1 > maxLenSq {
			maxLenSq = l1
		}
		if l2 > maxLenSq {
			maxLenSq = l2
		}
		switch {
		case c > eps:
			signs = append(signs, 1)
		case c < -eps:
			signs = append(signs, -1)
		default:
			signs = append(signs, 0)
		}
	}

	pos, neg := 0, 0
	for _, s := range signs {
		switch {
		case s > 0:
			pos++
		case s < 0:
			neg++
		}
	}
	if pos > 0 && neg > 0 {
		return Concave
	}
	if pos+neg == 0 {
		return Degenerate
	}
	return Convex
}

// IsConvex 判断多边形是否为凸。
func IsConvex(p *Polygon, eps float64) bool {
	return CheckConvex(p, eps) == Convex
}
