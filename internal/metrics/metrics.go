package metrics


import "sync/atomic"


type Counters struct {
		Total atomic.Int64
		Correct atomic.Int64
		Incorrect atomic.Int64
}


func (m *Counters) Snapshot() map[string]int64 {
	return map[string]int64{
		"total": m.Total.Load(),
		"correct": m.Correct.Load(),
		"incorrect": m.Incorrect.Load(),
	}
}