package inventory

import "errors"

type Service struct{ queue *Queue }

func NewService(queue *Queue) *Service { return &Service{queue: queue} }

func (s *Service) Submit(batchID string, items []Reservation) error {
	if batchID == "" || len(items) == 0 {
		return errors.New("batch id and items are required")
	}
	for _, item := range items {
		if item.SKU == "" || item.Quantity <= 0 {
			return errors.New("invalid reservation item")
		}
	}
	batchItems := append([]Reservation(nil), items...)
	s.queue.Enqueue(Batch{ID: batchID, Items: batchItems})
	return nil
}
