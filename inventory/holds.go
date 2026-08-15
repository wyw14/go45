package inventory

type Hold struct {
	Asked, Held int
	active      bool
}
type Stock struct{ Available int }

func (s *Stock) Reserve(n int) *Hold {
	h := &Hold{Asked: n, active: true}
	h.Held = n
	if h.Held > s.Available {
		h.Held = s.Available
	}
	s.Available -= h.Held
	return h
}
func (s *Stock) Cancel(h *Hold) {
	if !h.active {
		return
	}
	s.Available += h.Held
	h.active = false
}
