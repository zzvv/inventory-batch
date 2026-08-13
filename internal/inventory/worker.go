package inventory

type Worker struct{ queue *Queue }

func NewWorker(queue *Queue) *Worker { return &Worker{queue: queue} }

func (w *Worker) ProcessNext() (Batch, bool) { return w.queue.Next() }
