package service

import (
	"context"

	"github.com/zulfiqarviki/BE-remedi/internal/model"
	"github.com/zulfiqarviki/BE-remedi/internal/repository"
)

type StoreService struct {
	repo *repository.StoreRepository
}

func NewStoreService(repo *repository.StoreRepository) *StoreService {
	return &StoreService{repo: repo}
}

func (s *StoreService) ListProducts(ctx context.Context) ([]model.Product, error) {
	return s.repo.GetAllProducts(ctx)
}

func (s *StoreService) GetOrder(ctx context.Context, id int) (model.Order, error) {
	if id <= 0 {
		return model.Order{}, model.ErrInvalidInput
	}
	return s.repo.GetOrderByID(ctx, id)
}

func (s *StoreService) CreateOrder(ctx context.Context, req model.CreateOrderRequest) (model.Order, error) {
	if req.ProductID <= 0 || req.Quantity <= 0 {
		return model.Order{}, model.ErrInvalidInput
	}
	return s.repo.CreateOrder(ctx, req.ProductID, req.Quantity)
}
