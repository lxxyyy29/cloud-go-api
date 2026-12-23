// Package orders is the order domain layer. In fault mode the repository
// panics deep in the call chain so the recover middleware logs a real
// multi-line goroutine stack trace with source file:line frames.
package orders

type Order struct {
	ID     int     `json:"id"`
	Item   string  `json:"item"`
	Status string  `json:"status"`
	Amount float64 `json:"amount"`
}

type Repository struct{}

func (r *Repository) queryAll(faultOn bool) []Order {
	if faultOn {
		// Simulated downstream failure: connection pool exhausted.
		panic("orders repository: connection pool exhausted (simulated)")
	}
	return []Order{
		{ID: 1, Item: "demo-order-1", Status: "PAID", Amount: 19.99},
		{ID: 2, Item: "demo-order-2", Status: "SHIPPED", Amount: 49.99},
	}
}

type Service struct {
	repo *Repository
}

func NewService() *Service { return &Service{repo: &Repository{}} }

func (s *Service) List(faultOn bool) []Order {
	return s.listFromRepository(faultOn)
}

func (s *Service) listFromRepository(faultOn bool) []Order {
	return s.repo.queryAll(faultOn)
}
