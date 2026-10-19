package facade4logist

import (
	"context"
	"testing"

	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/logistus/backend/mocks4logist"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/stretchr/testify/assert"
	"go.uber.org/mock/gomock"
)

// newOrderParamsForOrder builds OrderWorkerParams wrapping the given order in space1 with user u1.
func newOrderParamsForOrder(order *dbo4logist.OrderDbo) *OrderWorkerParams {
	order.SpaceID = "space1"
	order.SpaceIDs = []coretypes.SpaceID{"space1"}
	order.UserIDs = []string{"u1"}
	spaceEntry := dbo4spaceus.NewSpaceEntry("space1")
	spaceEntry.Data = &dbo4spaceus.SpaceDbo{
		WithUserIDs: dbmodels.WithUserIDs{UserIDs: []string{"u1"}},
	}
	return &OrderWorkerParams{
		SpaceWorkerParams: &dal4spaceus.SpaceWorkerParams{Space: spaceEntry},
		Order:             dbo4logist.Order{Dto: order},
	}
}

// installRunOrderWorker swaps RunOrderWorker to drive the supplied order through the worker and
// returns a restore func.
func installRunOrderWorker(t *testing.T, order *dbo4logist.OrderDbo) func() {
	t.Helper()
	orig := RunOrderWorker
	RunOrderWorker = func(ctx facade.ContextWithUser, request dto4logist.OrderRequest, worker orderWorker) (err error) {
		tx := mocks4logist.MockTx(t)
		tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
		return worker(ctx, tx, newOrderParamsForOrder(order))
	}
	return func() { RunOrderWorker = orig }
}

func TestTxUpdateContainerPoint(t *testing.T) {
	t.Run("container_point_not_found", func(t *testing.T) {
		order := mocks4logist.ValidOrderDto1(t)
		params := newOrderParamsForOrder(order)
		err := txUpdateContainerPoint(params, dto4logist.UpdateContainerPointRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{
				ContainerID:     mocks4logist.Container1ID,
				ShippingPointID: "noSuchShippingPoint",
			},
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "container point not found")
	})

	t.Run("update_toload_arrival_and_departure_dates", func(t *testing.T) {
		order := mocks4logist.ValidOrderDto1(t)
		params := newOrderParamsForOrder(order)

		// Container2 at ShippingPoint1WithSingleContainerID has a load task and is the "To" of a segment.
		arrives := "2021-01-15"
		req := dto4logist.UpdateContainerPointRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{
				ContainerID:     mocks4logist.Container2ID,
				ShippingPointID: mocks4logist.ShippingPoint1WithSingleContainerID,
			},
			FreightPoint: dbo4logist.FreightPoint{
				ToLoad: &dbo4logist.FreightLoad{NumberOfPallets: 2, GrossWeightKg: 100, VolumeM3: 1},
			},
			ArrivesDate: &arrives,
		}

		err := txUpdateContainerPoint(params, req)
		assert.NoError(t, err)
		assert.True(t, params.Changed.ContainerPoints)

		cp := order.GetContainerPoint(mocks4logist.Container2ID, mocks4logist.ShippingPoint1WithSingleContainerID)
		assert.NotNil(t, cp)
		assert.NotNil(t, cp.ToLoad)
		assert.Equal(t, arrives, cp.Arrival.ScheduledDate)

		// The segment to this shipping point should have its Arrives date updated.
		assert.True(t, params.Changed.Segments)
		segment := order.GetSegmentByKey(dbo4logist.ContainerSegmentKey{
			ContainerID: mocks4logist.Container2ID,
			To:          dbo4logist.SegmentEndpoint{ShippingPointID: mocks4logist.ShippingPoint1WithSingleContainerID},
		})
		assert.NotNil(t, segment)
		assert.NotNil(t, segment.Dates)
		assert.Equal(t, arrives, segment.Dates.Arrives)
	})

	t.Run("empty_toload_is_cleared_and_departs_date_set", func(t *testing.T) {
		order := mocks4logist.ValidOrderDto1(t)
		params := newOrderParamsForOrder(order)

		// Container2 departs from Port2dock2shippingPointID (the From of a segment).
		// Pre-seed a Departure endpoint (production code writes into it directly).
		cpToSeed := order.GetContainerPoint(mocks4logist.Container2ID, mocks4logist.Port2dock2shippingPointID)
		cpToSeed.Departure = &dbo4logist.ContainerEndpoint{}

		departs := "2021-02-20"
		req := dto4logist.UpdateContainerPointRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{
				ContainerID:     mocks4logist.Container2ID,
				ShippingPointID: mocks4logist.Port2dock2shippingPointID,
			},
			FreightPoint: dbo4logist.FreightPoint{ToLoad: &dbo4logist.FreightLoad{}}, // empty => cleared
			DepartsDate:  &departs,
		}

		err := txUpdateContainerPoint(params, req)
		assert.NoError(t, err)

		cp := order.GetContainerPoint(mocks4logist.Container2ID, mocks4logist.Port2dock2shippingPointID)
		assert.NotNil(t, cp)
		assert.Nil(t, cp.ToLoad, "empty ToLoad must be cleared to nil")
		assert.Equal(t, departs, cp.Departure.ScheduledDate)

		assert.True(t, params.Changed.Segments)
		segment := order.GetSegmentByKey(dbo4logist.ContainerSegmentKey{
			ContainerID: mocks4logist.Container2ID,
			From:        dbo4logist.SegmentEndpoint{ShippingPointID: mocks4logist.Port2dock2shippingPointID},
		})
		assert.NotNil(t, segment)
		assert.NotNil(t, segment.Dates)
		assert.Equal(t, departs, segment.Dates.Departs)
	})

	t.Run("nil_segment_dates_initialized_on_arrival_and_departure", func(t *testing.T) {
		order := mocks4logist.ValidOrderDto1(t)
		params := newOrderParamsForOrder(order)

		// Set segment.Dates to nil
		segment := order.GetSegmentByKey(dbo4logist.ContainerSegmentKey{
			ContainerID: mocks4logist.Container2ID,
			To:          dbo4logist.SegmentEndpoint{ShippingPointID: mocks4logist.ShippingPoint1WithSingleContainerID},
		})
		segment.Dates = nil

		arrives := "2021-01-15"
		req := dto4logist.UpdateContainerPointRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{
				ContainerID:     mocks4logist.Container2ID,
				ShippingPointID: mocks4logist.ShippingPoint1WithSingleContainerID,
			},
			ArrivesDate: &arrives,
		}
		err := txUpdateContainerPoint(params, req)
		assert.NoError(t, err)
		assert.NotNil(t, segment.Dates)
		assert.Equal(t, arrives, segment.Dates.Arrives)

		// For departure
		segmentDep := order.GetSegmentByKey(dbo4logist.ContainerSegmentKey{
			ContainerID: mocks4logist.Container2ID,
			From:        dbo4logist.SegmentEndpoint{ShippingPointID: mocks4logist.Port2dock2shippingPointID},
		})
		segmentDep.Dates = nil
		cpDep := order.GetContainerPoint(mocks4logist.Container2ID, mocks4logist.Port2dock2shippingPointID)
		cpDep.Departure = &dbo4logist.ContainerEndpoint{}

		departs := "2021-02-20"
		reqDep := dto4logist.UpdateContainerPointRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{
				ContainerID:     mocks4logist.Container2ID,
				ShippingPointID: mocks4logist.Port2dock2shippingPointID,
			},
			DepartsDate: &departs,
		}
		errDep := txUpdateContainerPoint(params, reqDep)
		assert.NoError(t, errDep)
		assert.NotNil(t, segmentDep.Dates)
		assert.Equal(t, departs, segmentDep.Dates.Departs)
	})
}

func TestUpdateContainerPoint_Facade(t *testing.T) {
	order := mocks4logist.ValidOrderDto1(t)
	order.GetContainerPoint(mocks4logist.Container1ID, mocks4logist.Port2dock1shippingPointID).Departure = &dbo4logist.ContainerEndpoint{}
	restore := installRunOrderWorker(t, order)
	defer restore()

	departs := "2021-03-01"
	req := dto4logist.UpdateContainerPointRequest{
		ContainerPointRequest: dto4logist.ContainerPointRequest{
			OrderRequest:    dto4logist.NewOrderRequest("space1", "order1"),
			ContainerID:     mocks4logist.Container1ID,
			ShippingPointID: mocks4logist.Port2dock1shippingPointID,
		},
		DepartsDate: &departs,
	}
	err := UpdateContainerPoint(nil, req)
	assert.NoError(t, err)
	cp := order.GetContainerPoint(mocks4logist.Container1ID, mocks4logist.Port2dock1shippingPointID)
	assert.Equal(t, departs, cp.Departure.ScheduledDate)
}

func TestTxAddContainerPoints(t *testing.T) {
	t.Run("adds_new_container_point", func(t *testing.T) {
		order := mocks4logist.ValidOrderDto1(t)
		params := newOrderParamsForOrder(order)
		before := len(order.ContainerPoints)

		// Container3 has no container points yet in ValidOrderDto1.
		req := dto4logist.AddContainerPointsRequest{
			ContainerPoints: []dbo4logist.ContainerPoint{
				{
					ContainerID:     mocks4logist.Container3ID,
					ShippingPointID: mocks4logist.ShippingPoint3WithoutContainersID,
					ShippingPointBase: dbo4logist.ShippingPointBase{
						FreightPoint: dbo4logist.FreightPoint{
							Tasks: []dbo4logist.ShippingPointTask{dbo4logist.ShippingPointTaskLoad},
						},
					},
				},
			},
		}
		err := txAddContainerPoints(req, params)
		assert.NoError(t, err)
		assert.True(t, params.Changed.ContainerPoints)
		assert.Equal(t, before+1, len(order.ContainerPoints))
		assert.NotNil(t, order.GetContainerPoint(mocks4logist.Container3ID, mocks4logist.ShippingPoint3WithoutContainersID))
	})

	t.Run("merges_tasks_into_existing_container_point", func(t *testing.T) {
		order := mocks4logist.ValidOrderDto1(t)
		params := newOrderParamsForOrder(order)
		before := len(order.ContainerPoints)

		// Container1 at Port2dock1shippingPointID already exists with task "pick"; add "load".
		req := dto4logist.AddContainerPointsRequest{
			ContainerPoints: []dbo4logist.ContainerPoint{
				{
					ContainerID:     mocks4logist.Container1ID,
					ShippingPointID: mocks4logist.Port2dock1shippingPointID,
					ShippingPointBase: dbo4logist.ShippingPointBase{
						FreightPoint: dbo4logist.FreightPoint{
							Tasks: []dbo4logist.ShippingPointTask{dbo4logist.ShippingPointTaskLoad},
						},
					},
				},
			},
		}
		err := txAddContainerPoints(req, params)
		assert.NoError(t, err)
		assert.True(t, params.Changed.ContainerPoints)
		assert.Equal(t, before, len(order.ContainerPoints), "no new container point should be added")
		cp := order.GetContainerPoint(mocks4logist.Container1ID, mocks4logist.Port2dock1shippingPointID)
		assert.True(t, cp.HasTask(dbo4logist.ShippingPointTaskLoad))
		assert.True(t, cp.HasTask(dbo4logist.ShippingPointTaskPick))
	})

	t.Run("no_changes_when_task_already_present", func(t *testing.T) {
		order := mocks4logist.ValidOrderDto1(t)
		params := newOrderParamsForOrder(order)

		req := dto4logist.AddContainerPointsRequest{
			ContainerPoints: []dbo4logist.ContainerPoint{
				{
					ContainerID:     mocks4logist.Container1ID,
					ShippingPointID: mocks4logist.Port2dock1shippingPointID,
					ShippingPointBase: dbo4logist.ShippingPointBase{
						FreightPoint: dbo4logist.FreightPoint{
							Tasks: []dbo4logist.ShippingPointTask{dbo4logist.ShippingPointTaskPick},
						},
					},
				},
			},
		}
		err := txAddContainerPoints(req, params)
		assert.NoError(t, err)
		assert.False(t, params.Changed.ContainerPoints, "no change expected when task already present")
	})
}

func TestAddContainerPoints_Facade(t *testing.T) {
	order := mocks4logist.ValidOrderDto1(t)
	restore := installRunOrderWorker(t, order)
	defer restore()

	req := dto4logist.AddContainerPointsRequest{
		OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
		ContainerPoints: []dbo4logist.ContainerPoint{
			{
				ContainerID:     mocks4logist.Container3ID,
				ShippingPointID: mocks4logist.ShippingPoint3WithoutContainersID,
				ShippingPointBase: dbo4logist.ShippingPointBase{
					FreightPoint: dbo4logist.FreightPoint{
						Tasks: []dbo4logist.ShippingPointTask{dbo4logist.ShippingPointTaskLoad},
					},
				},
			},
		},
	}
	err := AddContainerPoints(nil, req)
	assert.NoError(t, err)
	assert.NotNil(t, order.GetContainerPoint(mocks4logist.Container3ID, mocks4logist.ShippingPoint3WithoutContainersID))
}

func TestTxDeleteContainerPoints(t *testing.T) {
	t.Run("nothing_to_delete_when_container_missing", func(t *testing.T) {
		order := mocks4logist.ValidOrderDto1(t)
		params := newOrderParamsForOrder(order)
		err := txDeleteContainerPoints(context.TODO(), nil, params, dto4logist.ContainerPointsRequest{
			ContainerID:      "noSuchContainer",
			ShippingPointIDs: []string{mocks4logist.Port2dock1shippingPointID},
		})
		assert.NoError(t, err)
		assert.False(t, params.Changed.ContainerPoints)
	})

	t.Run("deletes_container_points_and_segments", func(t *testing.T) {
		order := mocks4logist.ValidOrderDto1(t)
		params := newOrderParamsForOrder(order)
		beforeCP := len(order.ContainerPoints)
		beforeSeg := len(order.Segments)

		// Container2 has container points at Port2dock2shippingPointID and ShippingPoint1WithSingleContainerID,
		// and a segment between them.
		req := dto4logist.ContainerPointsRequest{
			ContainerID: mocks4logist.Container2ID,
			ShippingPointIDs: []string{
				mocks4logist.Port2dock2shippingPointID,
				mocks4logist.ShippingPoint1WithSingleContainerID,
			},
		}
		err := txDeleteContainerPoints(context.TODO(), nil, params, req)
		assert.NoError(t, err)
		assert.True(t, params.Changed.ContainerPoints)
		assert.Less(t, len(order.ContainerPoints), beforeCP)
		assert.Nil(t, order.GetContainerPoint(mocks4logist.Container2ID, mocks4logist.Port2dock2shippingPointID))
		assert.Less(t, len(order.Segments), beforeSeg, "the segment between the two deleted points must be removed")
	})

	t.Run("nothing_to_delete_when_shipping_point_not_matching", func(t *testing.T) {
		order := mocks4logist.ValidOrderDto1(t)
		params := newOrderParamsForOrder(order)
		req := dto4logist.ContainerPointsRequest{
			ContainerID:      mocks4logist.Container2ID,
			ShippingPointIDs: []string{"nonExistentShippingPointID"},
		}
		err := txDeleteContainerPoints(context.TODO(), nil, params, req)
		assert.NoError(t, err)
		assert.False(t, params.Changed.ContainerPoints)
	})
}

func TestDeleteContainerPoints_Facade(t *testing.T) {
	order := mocks4logist.ValidOrderDto1(t)
	restore := installRunOrderWorker(t, order)
	defer restore()

	req := dto4logist.ContainerPointsRequest{
		OrderRequest:     dto4logist.NewOrderRequest("space1", "order1"),
		ContainerID:      mocks4logist.Container1ID,
		ShippingPointIDs: []string{mocks4logist.Port2dock1shippingPointID},
	}
	err := DeleteContainerPoints(nil, req)
	assert.NoError(t, err)
	assert.Nil(t, order.GetContainerPoint(mocks4logist.Container1ID, mocks4logist.Port2dock1shippingPointID))
}
