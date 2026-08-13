package inventory

type Reservation struct {
	SKU      string
	Quantity int
}

type Batch struct {
	ID    string
	Items []Reservation
}
