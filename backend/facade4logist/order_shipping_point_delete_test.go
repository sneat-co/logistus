package facade4logist

import (
	"context"
	"fmt"
	"testing"

	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/logistus/backend/mocks4logist"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/stretchr/testify/assert"
)

func Test_txDeleteShippingPoint(t *testing.T) {
	ctx := context.Background()

	type args struct {
		params  *OrderWorkerParams
		request dto4logist.OrderShippingPointRequest
	}

	sharedPreAssert := func(t *testing.T, args args) {
		assert.False(t, args.params.Changed.HasChanges())
		assert.Equal(t, mocks4logist.Dto1ShippingPointsCount, len(args.params.Order.Dto.ShippingPoints), fmt.Sprintf("%+v", args.params.Order.Dto.ShippingPoints))
		assert.Equal(t, 1, len(args.params.Order.Dto.Segments), fmt.Sprintf("%+v", args.params.Order.Dto.Segments))
	}
	sharedPostAssert := func(t *testing.T, err error, args args) {
		assert.True(t, args.params.Changed.HasChanges())
		assert.Equal(t, mocks4logist.Dto1ShippingPointsCount-1, len(args.params.Order.Dto.ShippingPoints), fmt.Sprintf("%+v", args.params.Order.Dto.ShippingPoints))
		assert.Equal(t, 0, len(args.params.Order.Dto.Segments), fmt.Sprintf("%+v", args.params.Order.Dto.Segments))
	}
	tests := []struct {
		name       string
		args       args
		preAssert  func(t *testing.T, args args)
		postAssert func(t *testing.T, err error, args args)
	}{
		{
			name: "should_pass",
			args: args{
				params: &OrderWorkerParams{
					Order: dbo4logist.NewOrderWithData("space1", "order1", mocks4logist.ValidOrderDto1(t)),
				},
				request: dto4logist.OrderShippingPointRequest{
					ShippingPointID: mocks4logist.ShippingPoint1WithSingleContainerID,
					OrderRequest:    dto4logist.NewOrderRequest("space1", "order1"),
				},
			},
			preAssert: func(t *testing.T, args args) {
				t.Helper()
				sharedPreAssert(t, args)
			},
			postAssert: func(t *testing.T, err error, args args) {
				t.Helper()
				assert.Nil(t, err)
				sharedPostAssert(t, err, args)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tx := mocks4logist.MockTx(t)
			tt.preAssert(t, tt.args)
			err := txDeleteShippingPoint(ctx, tx, tt.args.params, tt.args.request)
			tt.postAssert(t, err, tt.args)
		})
	}

	t.Run("non_existing_shipping_point", func(t *testing.T) {
		params := &OrderWorkerParams{
			Order: dbo4logist.NewOrderWithData("space1", "order1", mocks4logist.ValidOrderDto1(t)),
		}
		req := dto4logist.OrderShippingPointRequest{
			ShippingPointID: "non_existent_sp",
			OrderRequest:    dto4logist.NewOrderRequest("space1", "order1"),
		}
		err := txDeleteShippingPoint(ctx, nil, params, req)
		assert.NoError(t, err)
		assert.False(t, params.Changed.ShippingPoints)
	})

	t.Run("with_location_and_unrelated_segments", func(t *testing.T) {
		orderDto := mocks4logist.ValidOrderDto1(t)
		// Add location to shipping point
		_, sp := orderDto.GetShippingPointByID(mocks4logist.ShippingPoint1WithSingleContainerID)
		sp.Location = &dbo4logist.ShippingPointLocation{
			ContactID: mocks4logist.Dispatcher1warehouse1ContactID,
		}
		// Add an unrelated segment
		orderDto.Segments = append(orderDto.Segments, &dbo4logist.ContainerSegment{
			ContainerSegmentKey: dbo4logist.ContainerSegmentKey{
				ContainerID: "c99",
				From:        dbo4logist.SegmentEndpoint{ShippingPointID: "other_sp_from"},
				To:          dbo4logist.SegmentEndpoint{ShippingPointID: "other_sp_to"},
			},
		})
		// Add an unrelated container point
		orderDto.ContainerPoints = append(orderDto.ContainerPoints, &dbo4logist.ContainerPoint{
			ContainerID:     "c99",
			ShippingPointID: "other_sp_from",
		})

		params := &OrderWorkerParams{
			Order: dbo4logist.NewOrderWithData("space1", "order1", orderDto),
		}
		req := dto4logist.OrderShippingPointRequest{
			ShippingPointID: mocks4logist.ShippingPoint1WithSingleContainerID,
			OrderRequest:    dto4logist.NewOrderRequest("space1", "order1"),
		}
		err := txDeleteShippingPoint(ctx, nil, params, req)
		assert.NoError(t, err)
		assert.True(t, params.Changed.ShippingPoints)
		assert.True(t, params.Changed.Segments)
		assert.True(t, params.Changed.ContainerPoints)
	})
}

func TestDeleteShippingPoint(t *testing.T) {
	origRunOrderWorker := RunOrderWorker
	defer func() { RunOrderWorker = origRunOrderWorker }()

	RunOrderWorker = func(ctx facade.ContextWithUser, request dto4logist.OrderRequest, worker orderWorker) (err error) {
		return worker(ctx, nil, &OrderWorkerParams{Order: dbo4logist.Order{Dto: &dbo4logist.OrderDbo{}}})
	}

	request := dto4logist.OrderShippingPointRequest{
		OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
	}
	err := DeleteShippingPoint(nil, request)
	assert.Nil(t, err)
}
