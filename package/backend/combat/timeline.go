package combat

import "container/heap"

// The clock uses integer millisecond ticks. Empty intervals have no side effects
// except linear energy regeneration, so advance can skip them exactly.
type callback struct {
	at, priority, order int
	run                 func()
}
type queue []callback

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	a, b := q[i], q[j]
	if a.at != b.at {
		return a.at < b.at
	}
	if a.priority != b.priority {
		return a.priority < b.priority
	}
	return a.order < b.order
}
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any)   { *q = append(*q, v.(callback)) }
func (q *queue) Pop() any {
	old := *q
	i := len(old) - 1
	v := old[i]
	old[i] = callback{}
	*q = old[:i]
	return v
}
func (s *simulation) schedule(delay, priority int, run func()) {
	s.serial++
	heap.Push(&s.pending, callback{s.now + delay, priority, s.serial, run})
}
func (s *simulation) energyMultiplier() float64 { return 1 + 0.004*float64(len(s.marks["wind"])) }
func (s *simulation) energyRate(slot int) float64 {
	key := "energyPerSecond"
	if slot != s.active {
		key = "benchEnergyPerSecond"
	}
	return Value(s.team[slot].def.Parameters[key], 0) * s.energyMultiplier()
}
func (s *simulation) elapse(end int) {
	for slot, a := range s.team {
		a.energy = min(100, a.energy+float64(end-s.now)/1000*s.energyRate(slot))
	}
	s.now = end
}
func (s *simulation) advance(end int) {
	for len(s.pending) > 0 && s.pending[0].at <= end {
		cb := heap.Pop(&s.pending).(callback)
		s.elapse(cb.at)
		cb.run()
	}
	s.elapse(end)
}
