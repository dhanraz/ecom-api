package products

import "context"

type Service interface {
	ListProducts(ctx context.Context) error
}

type serviceImpl struct {
}

func NewService() Service {
	return &serviceImpl{}
}

func (s *serviceImpl) ListProducts(ctx context.Context) error {
	return nil
}
