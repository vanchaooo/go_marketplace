package service

import (
	"context"
	"errors"
	"github.com/vanchaooo/go-marketplace/internal/model"
	"github.com/vanchaooo/go-marketplace/internal/repository"
)

func handleOrderErrors(err error) error {
	switch {
		case
			errors.Is(err, repository.ErrOrderNotFound):
			return ErrOrderNotFound
		
		case 
			errors.Is(err, repository.ErrCartIsEmpty):
			return ErrCartIsEmpty

		case
			errors.Is(err, repository.ErrCartItemNotFound):
			return ErrCartItemNotFound
		
		case
			errors.Is(err, repository.ErrOrderNotCancellable):
			return ErrOrderNotCancellable

		case
			errors.Is(err, repository.ErrNotEnoughStock):
			return ErrNotEnoughStock
		
		case errors.Is(err, repository.ErrInsufficientFunds):
			return ErrInsufficientFunds

		default:
			return err
	}
}

type OrderService struct {
	users  *repository.UserRepository
	orders *repository.OrderRepository
}

func NewOrderService(users  *repository.UserRepository, orders *repository.OrderRepository) *OrderService {
	return &OrderService{users: users, orders: orders}
}

func (s *OrderService) OrderItem(ctx context.Context, userID, productID int64) (model.Order, error) {
	if userID <= 0 || productID <= 0 {
		return model.Order{}, ErrInvalidID
	}
	exist, err := s.users.Exists(ctx, userID)
	if err != nil {
		return model.Order{}, err
	}
	if !exist {
		return model.Order{}, ErrUserNotFound
	}

	order, err := s.orders.Order(ctx, userID, productID)
	if err != nil {
		return model.Order{}, handleOrderErrors(err)
	}
	return order, nil
}

func (s *OrderService) OrderAllItems(ctx context.Context, userID int64) (model.Order, error) {
	if userID <= 0 {
		return model.Order{}, ErrInvalidID
	}
	exist, err := s.users.Exists(ctx, userID)
	if err != nil {
		return model.Order{}, err
	}
	if !exist {
		return model.Order{}, ErrUserNotFound
	}

	order, err := s.orders.OrderCart(ctx, userID)
	if err != nil {
		return model.Order{}, handleOrderErrors(err)
	}
	return order, nil
}

func (s *OrderService) GetOrder(ctx context.Context, userID, orderID int64) (model.Order, error) {
	if userID <= 0 || orderID <= 0{
		return model.Order{}, ErrInvalidID
	}
	exist, err := s.users.Exists(ctx, userID)
	if err != nil {
		return model.Order{}, err
	}
	if !exist {
		return model.Order{}, ErrUserNotFound
	}

	order, err := s.orders.Get(ctx, userID, orderID)
	if err != nil {
		return model.Order{}, handleOrderErrors(err)
	}
	return order, nil
}

func (s *OrderService) GetAllorders(ctx context.Context, userID int64) ([]model.Order, error) {
	if userID <= 0 {
		return nil, ErrInvalidID
	}
	exist, err := s.users.Exists(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !exist {
		return nil, ErrUserNotFound
	}

	orders, err := s.orders.GetAll(ctx, userID)
	if err != nil {
		return nil, handleOrderErrors(err)
	}
	return orders, nil
}

func (s *OrderService) CancelOrder(ctx context.Context, userID, orderID int64) (model.Order, error) {
	if userID <= 0 || orderID <= 0 {
		return model.Order{}, ErrInvalidID
	}
	exist, err := s.users.Exists(ctx, userID)
	if err != nil {
		return model.Order{}, err
	}
	if !exist {
		return model.Order{}, ErrUserNotFound
	}

	order, err := s.orders.Cancel(ctx, userID, orderID)
	if err != nil {
		return model.Order{}, handleOrderErrors(err)
	}
	return order, nil
}