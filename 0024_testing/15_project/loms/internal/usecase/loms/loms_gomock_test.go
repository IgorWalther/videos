package loms

import (
	"context"
	"errors"
	"testing"

	"github.com/igoroutine-courses/microservices.ecommerce.loms/internal/entity"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

func TestCreateOrderInsufficientStockWithMocks(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	t.Cleanup(func() {
		ctrl.Finish()
	})

	// arrange
	orderRepo := NewMockorderRepository(ctrl)
	stocksRepo := NewMockstocksRepository(ctrl)

	items := []entity.OrderItem{
		{
			SKU:   1001,
			Count: 2,
		},
	}

	svc := NewLomsService(orderRepo, stocksRepo)

	// assert
	stocksRepo.
		EXPECT().
		ReserveStocks(gomock.Any(), items).
		Return(false).
		Times(1)

	// action
	orderID, err := svc.CreateOrder(context.Background(), 42, items)

	require.ErrorIs(t, err, ErrInsufficientStock)
	require.Zero(t, orderID)
}

func TestCreateOrderCreateFailsReleasesReservedStocksWithMocks(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	expectedErr := errors.New("db error")

	orderRepo := NewMockorderRepository(ctrl)
	stocksRepo := NewMockstocksRepository(ctrl)

	items := []entity.OrderItem{
		{SKU: 1001, Count: 2},
		{SKU: 1002, Count: 3},
	}

	gomock.InOrder(
		stocksRepo.
			EXPECT().
			ReserveStocks(gomock.Any(), items).
			Return(true),

		orderRepo.
			EXPECT().
			CreateOrder(gomock.Any(), gomock.Any()).
			DoAndReturn(func(ctx context.Context, o *entity.Order) error {
				require.Equal(t, int64(42), o.UserID)
				require.Equal(t, entity.OrderStatusAwaitingPayment, o.Status)
				require.Equal(t, items, o.Items)
				require.False(t, o.CreatedAt.IsZero())
				require.False(t, o.UpdatedAt.IsZero())
				return expectedErr
			}),

		stocksRepo.
			EXPECT().
			ReleaseStock(gomock.Any(), uint32(1001), uint64(2)),
		stocksRepo.
			EXPECT().
			ReleaseStock(gomock.Any(), uint32(1002), uint64(3)),
	)

	svc := NewLomsService(orderRepo, stocksRepo)

	orderID, err := svc.CreateOrder(context.Background(), 42, items)

	require.ErrorIs(t, err, expectedErr)
	require.Zero(t, orderID)
}

func TestPayOrderInvalidStatusWithMocks(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	orderRepo := NewMockorderRepository(ctrl)
	stocksRepo := NewMockstocksRepository(ctrl)

	orderRepo.
		EXPECT().
		GetOrder(gomock.Any(), int64(123)).
		Return(&entity.Order{
			ID:     123,
			Status: entity.OrderStatusCancelled,
		}, true)

	svc := NewLomsService(orderRepo, stocksRepo)

	err := svc.PayOrder(context.Background(), 123)

	require.ErrorIs(t, err, ErrInvalidStatus)
}

func TestPayOrderSuccess(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	orderRepo := NewMockorderRepository(ctrl)
	stocksRepo := NewMockstocksRepository(ctrl)

	gomock.InOrder(
		orderRepo.
			EXPECT().
			GetOrder(gomock.Any(), int64(123)).
			Return(&entity.Order{
				ID:     123,
				Status: entity.OrderStatusAwaitingPayment,
			}, true),

		orderRepo.
			EXPECT().
			SetOrderStatus(gomock.Any(), int64(123), entity.OrderStatusPayed, gomock.Any()).
			Return(nil),
	)

	svc := NewLomsService(orderRepo, stocksRepo)

	err := svc.PayOrder(context.Background(), 123)

	require.NoError(t, err)
}

func TestCancelOrderInvalidStatus(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	orderRepo := NewMockorderRepository(ctrl)
	stocksRepo := NewMockstocksRepository(ctrl)

	orderRepo.
		EXPECT().
		GetOrder(gomock.Any(), int64(777)).
		Return(&entity.Order{
			ID:     777,
			Status: entity.OrderStatusPayed,
		}, true)

	svc := NewLomsService(orderRepo, stocksRepo)

	err := svc.CancelOrder(context.Background(), 777)

	require.ErrorIs(t, err, ErrInvalidStatus)
}

func TestCancelOrderReleasesStocksAndChangesStatus(t *testing.T) {
	t.Parallel()

	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	orderRepo := NewMockorderRepository(ctrl)
	stocksRepo := NewMockstocksRepository(ctrl)

	order := &entity.Order{
		ID:     777,
		Status: entity.OrderStatusAwaitingPayment,
		Items: []entity.OrderItem{
			{SKU: 1001, Count: 2},
			{SKU: 1002, Count: 1},
		},
	}

	gomock.InOrder(
		orderRepo.
			EXPECT().
			GetOrder(gomock.Any(), int64(777)).
			Return(order, true),

		stocksRepo.
			EXPECT().
			ReleaseStock(gomock.Any(), uint32(1001), uint64(2)),

		stocksRepo.
			EXPECT().
			ReleaseStock(gomock.Any(), uint32(1002), uint64(1)),

		orderRepo.
			EXPECT().
			SetOrderStatus(gomock.Any(), int64(777), entity.OrderStatusCancelled, gomock.Any()).
			Return(nil),
	)

	svc := NewLomsService(orderRepo, stocksRepo)

	err := svc.CancelOrder(context.Background(), 777)

	require.NoError(t, err)
}
