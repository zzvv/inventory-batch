package inventory

import "sync"

type Queue struct {
	mu      sync.Mutex
	batches []Batch
}

func (q *Queue) Enqueue(batch Batch) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.batches = append(q.batches, batch)
}

func (q *Queue) Next() (Batch, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.batches) == 0 {
		return Batch{}, false
	}
	batch := q.batches[0]
	q.batches = q.batches[1:]
	return batch, true
}
