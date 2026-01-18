package orders

import "context"

type handler struct {
	service Service
}

func newHandler(s *Service) *handler {
	return &handler{
		service: s,
	}
}

func (h *handler) ListOrders(ctx context.Context) []string {
	orders := []string{"order1", "order2", "order3"}
	return orders
}
