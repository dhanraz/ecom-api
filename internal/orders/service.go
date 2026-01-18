package orders

import (
	"context"
	"errors"
)

type Service interface {
	ListOrders(ct context.Context) ([]string, error)
}

type svc struct {
}

func NewService() Service {
	return &svc{}
}

func (svc *svc) ListOrders(ctx context.Context) ([]string, error) {
	orders := []string{"order1", "order2", "order3"}
	return orders, errors.New("some error occured")
}
