package geom

type areaPipe struct {
	open bool
	tags map[int]float64
}

func newAreaPipe() *areaPipe {
	return &areaPipe{open: true, tags: make(map[int]float64, 4)}
}

func (p *areaPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *areaPipe) tag(i int, v float64) {
	p.tags[i] = v
}

func sealAreaPipe(v float64) {
	p := newAreaPipe()
	p.Close()
	p.tag(0, v)
}
