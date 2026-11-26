package loms

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/stretchr/testify/require"
)

type orderRepositoryFake struct {
	createOrderFn    func(ctx context.Context, o *entity.Order) error
	getOrderFn       func(ctx context.Context, orderID int64) (*entity.Order, bool)
	setOrderStatusFn func(ctx context.Context, orderID int64, status entity.OrderStatus, updatedAt time.Time) error

	createOrderCalls    int
	getOrderCalls       int
	setOrderStatusCalls int

	lastCreatedOrder *entity.Order

	lastSetOrderStatusOrderID int64
	lastSetOrderStatusStatus  entity.OrderStatus
	lastSetOrderStatusTime    time.Time
}

func (f *orderRepositoryFake) CreateOrder(ctx context.Context, o *entity.Order) error {
	f.createOrderCalls++
	f.lastCreatedOrder = o

	if f.createOrderFn != nil {
		return f.createOrderFn(ctx, o)
	}

	return nil
}

func (f *orderRepositoryFake) GetOrder(ctx context.Context, orderID int64) (*entity.Order, bool) {
	f.getOrderCalls++

	if f.getOrderFn != nil {
		return f.getOrderFn(ctx, orderID)
	}

	return nil, false
}

func (f *orderRepositoryFake) SetOrderStatus(ctx context.Context, orderID int64, status entity.OrderStatus, updatedAt time.Time) error {
	f.setOrderStatusCalls++
	f.lastSetOrderStatusOrderID = orderID
	f.lastSetOrderStatusStatus = status
	f.lastSetOrderStatusTime = updatedAt

	if f.setOrderStatusFn != nil {
		return f.setOrderStatusFn(ctx, orderID, status, updatedAt)
	}

	return nil
}

type releaseCall struct {
	sku   uint32
	count uint64
}

type stocksRepositoryFake struct {
	reserveStocksFn func(ctx context.Context, items []entity.OrderItem) bool
	releaseStockFn  func(ctx context.Context, sku uint32, count uint64)

	reserveStocksCalls int
	releaseStockCalls  int

	lastReservedItems []entity.OrderItem
	released          []releaseCall
}

func (f *stocksRepositoryFake) ReserveStocks(ctx context.Context, items []entity.OrderItem) bool {
	f.reserveStocksCalls++
	f.lastReservedItems = append([]entity.OrderItem(nil), items...)

	if f.reserveStocksFn != nil {
		return f.reserveStocksFn(ctx, items)
	}

	return true
}

func (f *stocksRepositoryFake) ReleaseStock(ctx context.Context, sku uint32, count uint64) {
	f.releaseStockCalls++
	f.released = append(f.released, releaseCall{
		sku:   sku,
		count: count,
	})

	if f.releaseStockFn != nil {
		f.releaseStockFn(ctx, sku, count)
	}
}

func TestCreateOrderInsufficientStock(t *testing.T) {
	t.Parallel()

	orderRepo := &orderRepositoryFake{}
	stocksRepo := &stocksRepositoryFake{
		reserveStocksFn: func(ctx context.Context, items []entity.OrderItem) bool {
			return false
		},
	}

	svc := NewLomsService(orderRepo, stocksRepo)

	orderID, err := svc.CreateOrder(context.Background(), 42, []entity.OrderItem{
		{
			SKU:   1001,
			Count: 2,
		},
	})

	require.ErrorIs(t, err, ErrInsufficientStock)
	require.Zero(t, orderID)

	require.Equal(t, 1, stocksRepo.reserveStocksCalls)
	require.Equal(t, 0, stocksRepo.releaseStockCalls)
	require.Equal(t, 0, orderRepo.createOrderCalls)
}

func TestCreateOrderCreateFailsReleasesReservedStocks(t *testing.T) {
	t.Parallel()

	expectedErr := errors.New("db error")

	orderRepo := &orderRepositoryFake{
		createOrderFn: func(ctx context.Context, o *entity.Order) error {
			return expectedErr
		},
	}

	stocksRepo := &stocksRepositoryFake{
		reserveStocksFn: func(ctx context.Context, items []entity.OrderItem) bool {
			return true
		},
	}

	svc := NewLomsService(orderRepo, stocksRepo)

	orderID, err := svc.CreateOrder(context.Background(), 42, []entity.OrderItem{
		{SKU: 1001, Count: 2},
		{SKU: 1002, Count: 3},
	})

	require.ErrorIs(t, err, expectedErr)
	require.Zero(t, orderID)

	require.Equal(t, 1, stocksRepo.reserveStocksCalls)
	require.Equal(t, 1, orderRepo.createOrderCalls)

	require.Equal(t, 2, stocksRepo.releaseStockCalls)
	require.Equal(t, []releaseCall{
		{sku: 1001, count: 2},
		{sku: 1002, count: 3},
	}, stocksRepo.released)
}

func TestPayOrderInvalidStatus(t *testing.T) {
	t.Parallel()

	orderRepo := &orderRepositoryFake{
		getOrderFn: func(ctx context.Context, orderID int64) (*entity.Order, bool) {
			return &entity.Order{
				ID:     orderID,
				Status: entity.OrderStatusCancelled,
			}, true
		},
	}

	stocksRepo := &stocksRepositoryFake{}
	svc := NewLomsService(orderRepo, stocksRepo)

	err := svc.PayOrder(context.Background(), 123)

	require.ErrorIs(t, err, ErrInvalidStatus)
	require.Equal(t, 1, orderRepo.getOrderCalls)
	require.Equal(t, 0, orderRepo.setOrderStatusCalls)
}

func TestLomsServiceCancelOrderReleasesStocksAndChangesStatus(t *testing.T) {
	t.Parallel()

	orderRepo := &orderRepositoryFake{
		getOrderFn: func(ctx context.Context, orderID int64) (*entity.Order, bool) {
			return &entity.Order{
				ID:     orderID,
				Status: entity.OrderStatusAwaitingPayment,
				Items: []entity.OrderItem{
					{SKU: 1001, Count: 2},
					{SKU: 1002, Count: 1},
				},
			}, true
		},
	}

	stocksRepo := &stocksRepositoryFake{}
	svc := NewLomsService(orderRepo, stocksRepo)

	err := svc.CancelOrder(context.Background(), 777)
	require.NoError(t, err)

	require.Equal(t, 2, stocksRepo.releaseStockCalls)
	require.Equal(t, []releaseCall{
		{sku: 1001, count: 2},
		{sku: 1002, count: 1},
	}, stocksRepo.released)

	require.Equal(t, 1, orderRepo.setOrderStatusCalls)
	require.Equal(t, int64(777), orderRepo.lastSetOrderStatusOrderID)
	require.Equal(t, entity.OrderStatusCancelled, orderRepo.lastSetOrderStatusStatus)
	require.False(t, orderRepo.lastSetOrderStatusTime.IsZero())
}
