package gjk

// StepStats 记录迭代求解过程中的步进轨迹，供诊断与测试断言使用。
// 每次调用 Record 记下当前单纯形顶点数；无并发要求。
type StepStats struct {
	// Steps 是各步的单纯形规模（1~3）。
	Steps []int
	// MaxSimplex 是观察到的最大单纯形规模。
	MaxSimplex int
}

// Record 记录一步迭代的单纯形规模。
func (s *StepStats) Record(simplexSize int) {
	s.Steps = append(s.Steps, simplexSize)
	if simplexSize > s.MaxSimplex {
		s.MaxSimplex = simplexSize
	}
}

// Reset 清空统计。
func (s *StepStats) Reset() {
	s.Steps = s.Steps[:0]
	s.MaxSimplex = 0
}

// Total 返回累计步数。
func (s *StepStats) Total() int {
	return len(s.Steps)
}

// IterationBudget 管理一段求解的剩余迭代预算。
// 用它在 GJK/EPA 主循环中显式消耗步数，超限返回错误。
type IterationBudget struct {
	Remaining int
	Limit     int
}

// NewBudget 构造带上限的预算。
func NewBudget(limit int) *IterationBudget {
	return &IterationBudget{Remaining: limit, Limit: limit}
}

// Step 消耗一步迭代；返回剩余次数，-1 表示已超限。
func (b *IterationBudget) Step() int {
	if b.Remaining <= 0 {
		return -1
	}
	b.Remaining--
	return b.Remaining
}

// Exhausted 判断预算是否已耗尽。
func (b *IterationBudget) Exhausted() bool {
	return b.Remaining <= 0
}

// Used 返回已消耗的步数。
func (b *IterationBudget) Used() int {
	return b.Limit - b.Remaining
}
