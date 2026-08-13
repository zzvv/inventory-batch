package inventory

import "testing"

func TestSubmitSnapshotsItemsBeforeQueueing(t *testing.T) {
	queue := &Queue{}
	service := NewService(queue)
	worker := NewWorker(queue)
	items := []Reservation{{SKU: "sku-red", Quantity: 2}, {SKU: "sku-blue", Quantity: 1}}

	if err := service.Submit("batch-1", items); err != nil {
		t.Fatalf("Submit() error = %v", err)
	}
	items[0] = Reservation{SKU: "sku-replaced", Quantity: 99}
	items = append(items, Reservation{SKU: "sku-extra", Quantity: 4})

	batch, ok := worker.ProcessNext()
	if !ok {
		t.Fatal("ProcessNext() found no batch")
	}
	if len(batch.Items) != 2 {
		t.Fatalf("queued item count = %d, want 2", len(batch.Items))
	}
	if batch.Items[0] != (Reservation{SKU: "sku-red", Quantity: 2}) {
		t.Fatalf("queued first item = %+v, want original item", batch.Items[0])
	}
}

func TestSubmitRejectsInvalidItem(t *testing.T) {
	service := NewService(&Queue{})
	if err := service.Submit("batch-2", []Reservation{{SKU: "", Quantity: 1}}); err == nil {
		t.Fatal("Submit() error = nil, want validation error")
	}
}
