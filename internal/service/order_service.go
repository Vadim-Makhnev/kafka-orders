package service

import (
	"github.com/Vadim-Makhnev/orders-service/internal/model"
	"github.com/Vadim-Makhnev/orders-service/internal/repository"
)

type OrderService struct {
	repo *repository.OrderRepository
}

func NewOrderService(repo *repository.OrderRepository) *OrderService {
	return &OrderService{
		repo: repo,
	}
}

func (s *OrderService) CreateOrder(order *model.Order) error {
	return s.repo.Save(order)
}

func (s *OrderService) GetOrder(id string) (*model.Order, error) {
	return s.repo.FindByID(id)
}
