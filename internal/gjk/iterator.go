package gjk

type StepStats struct {
	Steps      []int
	MaxSimplex int
}

func (s *StepStats) Record(simplexSize int) {
	s.Steps = append(s.Steps, simplexSize)
	if simplexSize > s.MaxSimplex {
		s.MaxSimplex = simplexSize
	}
}

func (s *StepStats) Reset() {
	s.Steps = s.Steps[:0]
	s.MaxSimplex = 0
}

func (s *StepStats) Total() int {
	return len(s.Steps)
}

type IterationBudget struct {
	Remaining int
	Limit     int
}

func NewBudget(limit int) *IterationBudget {
	return &IterationBudget{Remaining: limit, Limit: limit}
}

func (b *IterationBudget) Step() int {
	if b.Remaining <= 0 {
		return -1
	}
	b.Remaining--
	return b.Remaining
}

func (b *IterationBudget) Exhausted() bool {
	return b.Remaining <= 0
}

func (b *IterationBudget) Used() int {
	return b.Limit - b.Remaining
}
