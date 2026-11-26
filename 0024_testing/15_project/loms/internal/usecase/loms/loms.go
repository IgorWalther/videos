package loms

import (
	"context"
	"errors"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
)

var (
	ErrOrderNotFound     = errors.New("order not found")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrInvalidStatus     = errors.New("invalid order status for operation")
)

//go:generate mockgen -source=loms.go -destination=loms_mocks_test.go -package=loms
type (
	orderRepository interface {
		CreateOrder(ctx context.Context, o *entity.Order) error
		GetOrder(ctx context.Context, orderID int64) (*entity.Order, bool)
		SetOrderStatus(ctx context.Context, orderID int64, status entity.OrderStatus, updatedAt time.Time) error
	}

	stocksRepository interface {
		ReserveStocks(ctx context.Context, items []entity.OrderItem) bool
		ReleaseStock(ctx context.Context, sku uint32, count uint64)
	}
)

func NewLomsService(
	orderRepository orderRepository,
	stocksRepository stocksRepository,
) *lomsService {
	return &lomsService{
		orderRepository:  orderRepository,
		stocksRepository: stocksRepository,
	}
}

type lomsService struct {
	orderRepository  orderRepository
	stocksRepository stocksRepository
}

func (s *lomsService) CreateOrder(ctx context.Context, userID int64, items []entity.OrderItem) (int64, error) {
	orderItems := make([]entity.OrderItem, len(items))

	for i := range items {
		orderItems[i] = entity.OrderItem{
			SKU:   items[i].SKU,
			Count: items[i].Count,
		}
	}

	if !s.stocksRepository.ReserveStocks(ctx, orderItems) {
		return 0, ErrInsufficientStock
	}

	now := time.Now()
	o := &entity.Order{
		UserID:    userID,
		Status:    entity.OrderStatusAwaitingPayment,
		Items:     orderItems,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.orderRepository.CreateOrder(ctx, o); err != nil {
		for _, it := range orderItems {
			s.stocksRepository.ReleaseStock(ctx, it.SKU, uint64(it.Count))
		}

		return 0, err
	}

	return o.ID, nil
}

func (s *lomsService) GetOrder(ctx context.Context, orderID int64) (*entity.Order, error) {
	o, ok := s.orderRepository.GetOrder(ctx, orderID)

	if !ok {
		return nil, ErrOrderNotFound
	}

	return o, nil
}

func (s *lomsService) PayOrder(ctx context.Context, orderID int64) error {
	o, ok := s.orderRepository.GetOrder(ctx, orderID)

	if !ok {
		return ErrOrderNotFound
	}

	if o.Status != entity.OrderStatusAwaitingPayment {
		return ErrInvalidStatus
	}

	now := time.Now()
	return s.orderRepository.SetOrderStatus(ctx, orderID, entity.OrderStatusPayed, now)
}

func (s *lomsService) CancelOrder(ctx context.Context, orderID int64) error {
	o, ok := s.orderRepository.GetOrder(ctx, orderID)

	if !ok {
		return ErrOrderNotFound
	}

	if o.Status != entity.OrderStatusAwaitingPayment { // TODO: тест на это
		return ErrInvalidStatus
	}

	for _, it := range o.Items {
		s.stocksRepository.ReleaseStock(ctx, it.SKU, uint64(it.Count))
	}

	now := time.Now()
	return s.orderRepository.SetOrderStatus(ctx, orderID, entity.OrderStatusCancelled, now)
}
