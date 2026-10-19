package facade4logist

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/mocks/mock_dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/contactus/backend/dbo4contactus"
	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/logistus/backend/mocks4logist"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

// TestSetContainerEndpointFields_TimesAndUnknownNames covers the request.Times handling plus the
// unknown date-name and unknown time-name error branches of txSetContainerEndpointFields.
func TestSetContainerEndpointFields_TimesAndUnknownNames(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)

	newParams := func() (*OrderWorkerParams, *dbo4logist.OrderDbo) {
		orderDto := &dbo4logist.OrderDbo{
			WithContainerPoints: dbo4logist.WithContainerPoints{
				ContainerPoints: []*dbo4logist.ContainerPoint{
					{ContainerID: "c1", ShippingPointID: "sp1"},
				},
			},
		}
		return &OrderWorkerParams{Order: dbo4logist.Order{Dto: orderDto}}, orderDto
	}

	t.Run("sets_scheduled_and_actual_times", func(t *testing.T) {
		params, orderDto := newParams()
		request := dto4logist.SetContainerEndpointFieldsRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{ContainerID: "c1", ShippingPointID: "sp1"},
			Side:                  dbo4logist.EndpointSideDeparture,
			Dates:                 map[string]string{"scheduledDate": "2030-01-01"},
			Times:                 map[string]string{"scheduledTime": "08:00", "actualTime": "08:15"},
		}
		require.NoError(t, txSetContainerEndpointFields(ctx, tx, params, request))
		require.NotNil(t, orderDto.ContainerPoints[0].Departure)
		assert.Equal(t, "08:00", orderDto.ContainerPoints[0].Departure.ScheduledTime)
		assert.Equal(t, "08:15", orderDto.ContainerPoints[0].Departure.ActualTime)
	})

	t.Run("unknown_date_name", func(t *testing.T) {
		params, _ := newParams()
		request := dto4logist.SetContainerEndpointFieldsRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{ContainerID: "c1", ShippingPointID: "sp1"},
			Side:                  dbo4logist.EndpointSideArrival,
			Dates:                 map[string]string{"bogusDate": "2030-01-01"},
		}
		require.Error(t, txSetContainerEndpointFields(ctx, tx, params, request))
	})

	t.Run("unknown_time_name", func(t *testing.T) {
		params, _ := newParams()
		request := dto4logist.SetContainerEndpointFieldsRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{ContainerID: "c1", ShippingPointID: "sp1"},
			Side:                  dbo4logist.EndpointSideArrival,
			Times:                 map[string]string{"bogusTime": "08:00"},
		}
		require.Error(t, txSetContainerEndpointFields(ctx, tx, params, request))
	})

	t.Run("container_point_not_found", func(t *testing.T) {
		params, _ := newParams()
		request := dto4logist.SetContainerEndpointFieldsRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{ContainerID: "cX", ShippingPointID: "spX"},
			Side:                  dbo4logist.EndpointSideArrival,
		}
		err := txSetContainerEndpointFields(ctx, tx, params, request)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "container point not found")
	})
}

func newOrderWorkerParams(order *dbo4logist.OrderDbo) *OrderWorkerParams {
	return &OrderWorkerParams{
		SpaceWorkerParams: &dal4spaceus.SpaceWorkerParams{
			Space: dbo4spaceus.NewSpaceEntry("space1"),
		},
		Order: dbo4logist.NewOrderWithData("space1", "order1", order),
	}
}

// TestDeleteSegments_InvalidRequest verifies the public DeleteSegments rejects an invalid request.
func TestDeleteSegments_InvalidRequest(t *testing.T) {
	err := DeleteSegments(nil, dto4logist.DeleteSegmentsRequest{})
	require.Error(t, err)
}

// TestDeleteSegments_ClearsDepartureScheduledDate covers the branch that clears the departure
// scheduled date of the "from" container point when its segment is deleted.
func TestDeleteSegments_ClearsDepartureScheduledDate(t *testing.T) {
	order := mocks4logist.ValidOrderDto1(t)

	// The single segment goes Container2 from Port2dock2shippingPointID.
	segment := order.Segments[0]
	fromCP := order.GetContainerPoint(segment.ContainerID, segment.From.ShippingPointID)
	require.NotNil(t, fromCP)
	fromCP.Departure = &dbo4logist.ContainerEndpoint{ScheduledDate: "2030-09-09"}

	params := newOrderWorkerParams(order)
	request := dto4logist.DeleteSegmentsRequest{
		OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
		SegmentsFilter: dbo4logist.SegmentsFilter{
			ContainerIDs:        []string{segment.ContainerID},
			FromShippingPointID: segment.From.ShippingPointID,
		},
	}

	require.NoError(t, deleteSegments(params, request))
	assert.Equal(t, 0, len(order.Segments))
	assert.Equal(t, "", fromCP.Departure.ScheduledDate)
	assert.True(t, params.Changed.ContainerPoints)
}

// TestAddSegments_InvalidRequest verifies the public AddSegments rejects an invalid request before
// touching the DB.
func TestAddSegments_InvalidRequest(t *testing.T) {
	// Empty request: missing containers / endpoints => Validate() should fail.
	err := AddSegments(nil, dto4logist.AddSegmentsRequest{})
	require.Error(t, err)
}

// TestAddSegmentsTx_InvalidRequest verifies addSegmentsTx wraps request validation errors.
func TestAddSegmentsTx_InvalidRequest(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
	params := newOrderWorkerParams(order)

	err := addSegmentsTx(ctx, tx, params, dto4logist.AddSegmentsRequest{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid request")
}

// TestAddSegment_WithByParty exercises the optional "By" (trucker) counterparty branch of
// addSegment, asserting the trucker is recorded on the segment.
func TestAddSegment_WithByParty(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
	params := newOrderWorkerParams(order)

	request := dto4logist.AddSegmentsRequest{
		From: dto4logist.AddSegmentEndpoint{
			AddSegmentParty: dto4logist.AddSegmentParty{
				Counterparty: dbo4logist.SegmentCounterparty{
					ContactID: mocks4logist.Port2dock1ContactID,
					Role:      dbo4logist.CounterpartyRolePickPoint,
				},
			},
		},
		To: dto4logist.AddSegmentEndpoint{
			AddSegmentParty: dto4logist.AddSegmentParty{
				Counterparty: dbo4logist.SegmentCounterparty{
					ContactID: mocks4logist.Dispatcher1warehouse1ContactID,
					Role:      dbo4logist.CounterpartyRoleDispatchPoint,
				},
			},
		},
		By: &dto4logist.AddSegmentParty{
			Counterparty: dbo4logist.SegmentCounterparty{
				ContactID: mocks4logist.Trucker1ContactID,
				Role:      dbo4logist.CounterpartyRoleTrucker,
			},
		},
	}

	container := dto4logist.SegmentContainerData{ID: mocks4logist.Container1ID}
	changes, err := addSegment(ctx, tx, params, request, container)
	require.NoError(t, err)
	assert.True(t, changes.Counterparties)

	require.Equal(t, 1, len(order.Segments))
	segment := order.Segments[0]
	assert.Equal(t, mocks4logist.Trucker1ContactID, segment.ByContactID)
}

// TestAddOrUpdateShippingPoints_NilEndpointGuard reproduces the nil-pointer dereference that
// occurred when a segment carried Dates but the ContainerEndpoints.Departure/Arrival pointers were
// nil. addOrUpdateShippingPoints must allocate the endpoint before setting its ScheduledDate.
func TestAddOrUpdateShippingPoints_NilEndpointGuard(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)

	const fromContactID, toContactID = "fromCP", "toCP"

	order := &dbo4logist.OrderDbo{
		WithShippingPoints: dbo4logist.WithShippingPoints{
			ShippingPoints: []*dbo4logist.OrderShippingPoint{
				{ID: "sp_from", Counterparty: dbo4logist.ShippingPointCounterparty{ContactID: fromContactID}},
				{ID: "sp_to", Counterparty: dbo4logist.ShippingPointCounterparty{ContactID: toContactID}},
			},
		},
	}
	params := newOrderWorkerParams(order)

	segment := &dbo4logist.ContainerSegment{
		ContainerSegmentKey: dbo4logist.ContainerSegmentKey{
			ContainerID: "c1",
			From:        dbo4logist.SegmentEndpoint{SegmentCounterparty: dbo4logist.SegmentCounterparty{ContactID: fromContactID, Role: dbo4logist.CounterpartyRoleTrucker}},
			To:          dbo4logist.SegmentEndpoint{SegmentCounterparty: dbo4logist.SegmentCounterparty{ContactID: toContactID, Role: dbo4logist.CounterpartyRoleTrucker}},
		},
		Dates: &dbo4logist.SegmentDates{Departs: "2030-01-01", Arrives: "2030-01-02"},
	}
	containerData := dto4logist.SegmentContainerData{ID: "c1"}

	require.NotPanics(t, func() {
		err := addOrUpdateShippingPoints(ctx, tx, params, order, segment, containerData)
		require.NoError(t, err)
	})

	fromCP := order.GetContainerPoint("c1", "sp_from")
	require.NotNil(t, fromCP)
	require.NotNil(t, fromCP.Departure)
	assert.Equal(t, "2030-01-01", fromCP.Departure.ScheduledDate)

	toCP := order.GetContainerPoint("c1", "sp_to")
	require.NotNil(t, toCP)
	require.NotNil(t, toCP.Arrival)
	assert.Equal(t, "2030-01-02", toCP.Arrival.ScheduledDate)
}

// TestAddSegment_ContainerNotFound verifies the error path when the referenced container is absent.
func TestAddSegment_ContainerNotFound(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
	params := newOrderWorkerParams(order)

	request := dto4logist.AddSegmentsRequest{
		From: dto4logist.AddSegmentEndpoint{AddSegmentParty: dto4logist.AddSegmentParty{
			Counterparty: dbo4logist.SegmentCounterparty{ContactID: mocks4logist.Port2dock1ContactID, Role: dbo4logist.CounterpartyRolePickPoint},
		}},
		To: dto4logist.AddSegmentEndpoint{AddSegmentParty: dto4logist.AddSegmentParty{
			Counterparty: dbo4logist.SegmentCounterparty{ContactID: mocks4logist.Dispatcher1warehouse1ContactID, Role: dbo4logist.CounterpartyRoleDispatchPoint},
		}},
	}

	_, err := addSegment(ctx, tx, params, request, dto4logist.SegmentContainerData{ID: "nosuchcontainer"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "container not found")
}

// TestAddSegment_DuplicateSegmentFails verifies that adding the same segment key twice fails.
func TestAddSegment_DuplicateSegmentFails(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
	params := newOrderWorkerParams(order)

	request := dto4logist.AddSegmentsRequest{
		From: dto4logist.AddSegmentEndpoint{AddSegmentParty: dto4logist.AddSegmentParty{
			Counterparty: dbo4logist.SegmentCounterparty{ContactID: mocks4logist.Port2dock1ContactID, Role: dbo4logist.CounterpartyRolePickPoint},
		}},
		To: dto4logist.AddSegmentEndpoint{AddSegmentParty: dto4logist.AddSegmentParty{
			Counterparty: dbo4logist.SegmentCounterparty{ContactID: mocks4logist.Dispatcher1warehouse1ContactID, Role: dbo4logist.CounterpartyRoleDispatchPoint},
		}},
	}
	container := dto4logist.SegmentContainerData{ID: mocks4logist.Container1ID}

	// Pre-seed a segment whose key exactly matches what addSegment will build for this request
	// (with empty shipping-point IDs), so the duplicate guard fires.
	order.Segments = append(order.Segments, &dbo4logist.ContainerSegment{
		ContainerSegmentKey: dbo4logist.ContainerSegmentKey{
			ContainerID: mocks4logist.Container1ID,
			From:        dbo4logist.SegmentEndpoint{SegmentCounterparty: request.From.Counterparty},
			To:          dbo4logist.SegmentEndpoint{SegmentCounterparty: request.To.Counterparty},
		},
	})

	_, err := addSegment(ctx, tx, params, request, container)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "segment already exists")
}

// TestAddContainerPoint_NewWithLoadAndUnload covers the "new container point" branch including the
// ToLoad / ToUnload / ContainerEndpoints assignments.
func TestAddContainerPoint_NewWithLoadAndUnload(t *testing.T) {
	order := mocks4logist.ValidOrderWith3UnassignedContainers(t)

	containerData := dto4logist.SegmentContainerData{
		ID: mocks4logist.Container1ID,
		FreightPoint: dbo4logist.FreightPoint{
			Tasks:    []dbo4logist.ShippingPointTask{dbo4logist.ShippingPointTaskLoad},
			ToLoad:   &dbo4logist.FreightLoad{NumberOfPallets: 2, GrossWeightKg: 100, VolumeM3: 1},
			ToUnload: &dbo4logist.FreightLoad{NumberOfPallets: 1, GrossWeightKg: 50, VolumeM3: 1},
		},
	}
	endpoints := dbo4logist.ContainerEndpoints{
		Arrival: &dbo4logist.ContainerEndpoint{ScheduledDate: "2030-02-02"},
	}

	addContainerPoint(order, "sp-new", containerData, endpoints)

	cp := order.GetContainerPoint(mocks4logist.Container1ID, "sp-new")
	require.NotNil(t, cp)
	require.NotNil(t, cp.ToLoad)
	assert.Equal(t, 2, cp.ToLoad.NumberOfPallets)
	require.NotNil(t, cp.ToUnload)
	assert.Equal(t, 1, cp.ToUnload.NumberOfPallets)
	require.NotNil(t, cp.Arrival)
	assert.Equal(t, "2030-02-02", cp.Arrival.ScheduledDate)
}

// TestAddContainerPoint_UpdatesExisting covers the branch where the container point already exists
// and its load and endpoints are updated in place.
func TestAddContainerPoint_UpdatesExisting(t *testing.T) {
	order := mocks4logist.ValidOrderWith3UnassignedContainers(t)

	// Seed an existing container point.
	addContainerPoint(order, "sp-x", dto4logist.SegmentContainerData{
		ID:           mocks4logist.Container1ID,
		FreightPoint: dbo4logist.FreightPoint{Tasks: []dbo4logist.ShippingPointTask{dbo4logist.ShippingPointTaskLoad}},
	}, dbo4logist.ContainerEndpoints{})
	before := len(order.ContainerPoints)

	// Now update the same (containerID, shippingPointID) pair.
	addContainerPoint(order, "sp-x", dto4logist.SegmentContainerData{
		ID: mocks4logist.Container1ID,
		FreightPoint: dbo4logist.FreightPoint{
			Tasks:    []dbo4logist.ShippingPointTask{dbo4logist.ShippingPointTaskLoad},
			ToLoad:   &dbo4logist.FreightLoad{NumberOfPallets: 5, GrossWeightKg: 10, VolumeM3: 1},
			ToUnload: &dbo4logist.FreightLoad{NumberOfPallets: 3, GrossWeightKg: 5, VolumeM3: 1},
		},
	}, dbo4logist.ContainerEndpoints{
		Departure: &dbo4logist.ContainerEndpoint{ScheduledDate: "2030-03-03"},
	})

	// No new container point should have been appended.
	assert.Equal(t, before, len(order.ContainerPoints))
	cp := order.GetContainerPoint(mocks4logist.Container1ID, "sp-x")
	require.NotNil(t, cp)
	require.NotNil(t, cp.ToLoad)
	assert.Equal(t, 5, cp.ToLoad.NumberOfPallets)
	require.NotNil(t, cp.Departure)
	assert.Equal(t, "2030-03-03", cp.Departure.ScheduledDate)
}

// TestAddShippingPointToOrderIfNeeded_ExistingShortCircuits verifies that no DB lookup happens when
// the shipping point for the contact already exists in the order.
func TestAddShippingPointToOrderIfNeeded_ExistingShortCircuits(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidOrderDto1(t)

	// ValidOrderDto1 already has a shipping point whose Location.ContactID == Port2dock1ContactID.
	sp, err := addShippingPointToOrderIfNeeded(ctx, tx, "space1", order, "from", dbo4logist.SegmentCounterparty{
		ContactID: mocks4logist.Port2dock1ContactID,
		Role:      dbo4logist.CounterpartyRolePickPoint,
	})
	require.NoError(t, err)
	require.NotNil(t, sp)
	assert.Equal(t, mocks4logist.Port2dock1ContactID, sp.Location.ContactID)
}

// TestAddShippingPointToOrderIfNeeded_DropPointTo covers the drop_point + "to" task branch and the
// creation of a brand-new shipping point from contacts loaded via the DB mock.
func TestAddShippingPointToOrderIfNeeded_DropPointTo(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidEmptyOrder(t)

	sp, err := addShippingPointToOrderIfNeeded(ctx, tx, "space1", order, "to", dbo4logist.SegmentCounterparty{
		ContactID: mocks4logist.Port2dock2ContactID,
		Role:      dbo4logist.CounterpartyRoleDropPoint,
	})
	require.NoError(t, err)
	require.NotNil(t, sp)
	require.Equal(t, 1, len(sp.Tasks))
	assert.Equal(t, dbo4logist.ShippingPointTaskDrop, sp.Tasks[0])
	// Parent (port) becomes the shipping point counterparty.
	assert.Equal(t, mocks4logist.Port2ContactID, sp.Counterparty.ContactID)
}

// TestAddShippingPointToOrderIfNeeded_MissingParentFails covers the error path where the contact
// referenced by the counterparty has no parent contact (a company used where a location is needed).
func TestAddShippingPointToOrderIfNeeded_MissingParentFails(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidEmptyOrder(t)

	// Dispatcher1ContactID is a company contact (no ParentID).
	_, err := addShippingPointToOrderIfNeeded(ctx, tx, "space1", order, "from", dbo4logist.SegmentCounterparty{
		ContactID: mocks4logist.Dispatcher1ContactID,
		Role:      dbo4logist.CounterpartyRolePickPoint,
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no reference to parent")
}

// TestAddShippingPointToOrderIfNeeded_DispatchPointLoadTask covers the dispatch_point role branch
// which assigns the "load" task.
func TestAddShippingPointToOrderIfNeeded_DispatchPointLoadTask(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidEmptyOrder(t)

	sp, err := addShippingPointToOrderIfNeeded(ctx, tx, "space1", order, "from", dbo4logist.SegmentCounterparty{
		ContactID: mocks4logist.Dispatcher1warehouse1ContactID,
		Role:      dbo4logist.CounterpartyRoleDispatchPoint,
	})
	require.NoError(t, err)
	require.NotNil(t, sp)
	require.Equal(t, 1, len(sp.Tasks))
	assert.Equal(t, dbo4logist.ShippingPointTaskLoad, sp.Tasks[0])
}

// TestAddCounterpartyToOrderIfNeeded_DropPointAddsParentPort covers the drop_point branch which
// derives a port_to parent counterparty and records a RefNumber.
func TestAddCounterpartyToOrderIfNeeded_DropPointAddsParentPort(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidEmptyOrder(t)

	changes, err := addCounterpartyToOrderIfNeeded(ctx, tx, "space1", order, "to", dto4logist.AddSegmentEndpoint{
		AddSegmentParty: dto4logist.AddSegmentParty{
			RefNumber: "REF-1",
			Counterparty: dbo4logist.SegmentCounterparty{
				ContactID: mocks4logist.Port2dock1ContactID,
				Role:      dbo4logist.CounterpartyRoleDropPoint,
			},
		},
	})
	require.NoError(t, err)
	assert.True(t, changes.Counterparties)

	// The drop point counterparty was added with the ref number.
	_, dropCp := order.GetCounterpartyByRoleAndContactID(dbo4logist.CounterpartyRoleDropPoint, mocks4logist.Port2dock1ContactID)
	require.NotNil(t, dropCp)
	assert.Equal(t, "REF-1", dropCp.RefNumber)

	// Its parent port_to counterparty was derived from the contact's ParentID.
	_, portCp := order.GetCounterpartyByRoleAndContactID(dbo4logist.CounterpartyRolePortTo, mocks4logist.Port2ContactID)
	require.NotNil(t, portCp)
}

// TestAddCounterpartyToOrderIfNeeded_AlreadyPresentNoChange verifies the short-circuit when the
// counterparty already exists in the order.
func TestAddCounterpartyToOrderIfNeeded_AlreadyPresentNoChange(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidOrderDto1(t)

	changes, err := addCounterpartyToOrderIfNeeded(ctx, tx, "space1", order, "from", dto4logist.AddSegmentEndpoint{
		AddSegmentParty: dto4logist.AddSegmentParty{
			Counterparty: dbo4logist.SegmentCounterparty{
				ContactID: mocks4logist.Port2dock1ContactID,
				Role:      dbo4logist.CounterpartyRolePickPoint,
			},
		},
	})
	require.NoError(t, err)
	assert.False(t, changes.Counterparties)
	assert.False(t, changes.Contacts)
}

func TestAddSegmentsTx_AddSegmentFails(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
	params := newOrderWorkerParams(order)
	req := dto4logist.AddSegmentsRequest{
		OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
		Containers: []dto4logist.SegmentContainerData{
			{ID: "non-existent-container"},
		},
		From: dto4logist.AddSegmentEndpoint{
			AddSegmentParty: dto4logist.AddSegmentParty{
				Counterparty: dbo4logist.SegmentCounterparty{ContactID: mocks4logist.Dispatcher1warehouse1ContactID, Role: dbo4logist.CounterpartyRoleDispatchPoint},
			},
		},
		To: dto4logist.AddSegmentEndpoint{
			AddSegmentParty: dto4logist.AddSegmentParty{
				Counterparty: dbo4logist.SegmentCounterparty{ContactID: mocks4logist.Port2dock1ContactID, Role: dbo4logist.CounterpartyRoleDropPoint},
			},
		},
	}
	err := addSegmentsTx(ctx, tx, params, req)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to add container for segment")
}

func TestAddSegment_Dates(t *testing.T) {
	ctx := context.Background()
	tx := mocks4logist.MockTx(t)
	order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
	params := newOrderWorkerParams(order)
	req := dto4logist.AddSegmentsRequest{
		OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
		Containers: []dto4logist.SegmentContainerData{
			{ID: mocks4logist.Container1ID},
		},
		From: dto4logist.AddSegmentEndpoint{
			Date: "2026-01-01",
			AddSegmentParty: dto4logist.AddSegmentParty{
				Counterparty: dbo4logist.SegmentCounterparty{ContactID: mocks4logist.Dispatcher1warehouse1ContactID, Role: dbo4logist.CounterpartyRoleDispatchPoint},
			},
		},
		To: dto4logist.AddSegmentEndpoint{
			Date: "2026-01-02",
			AddSegmentParty: dto4logist.AddSegmentParty{
				Counterparty: dbo4logist.SegmentCounterparty{ContactID: mocks4logist.Port2dock1ContactID, Role: dbo4logist.CounterpartyRoleDropPoint},
			},
		},
	}
	changes, err := addSegment(ctx, tx, params, req, req.Containers[0])
	require.NoError(t, err)
	_ = changes
	seg := order.Segments[len(order.Segments)-1]
	require.NotNil(t, seg.Dates)
	assert.Equal(t, "2026-01-01", seg.Dates.Departs)
	assert.Equal(t, "2026-01-02", seg.Dates.Arrives)
}

func TestAddSegment_CounterpartyErrors(t *testing.T) {
	ctx := context.Background()
	order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
	params := newOrderWorkerParams(order)

	t.Run("from_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db from error"))

		req := dto4logist.AddSegmentsRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Containers: []dto4logist.SegmentContainerData{
				{ID: mocks4logist.Container1ID},
			},
			From: dto4logist.AddSegmentEndpoint{
				AddSegmentParty: dto4logist.AddSegmentParty{
					Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c_from", Role: dbo4logist.CounterpartyRoleDispatchPoint},
				},
			},
			To: dto4logist.AddSegmentEndpoint{
				AddSegmentParty: dto4logist.AddSegmentParty{
					Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c_to", Role: dbo4logist.CounterpartyRoleDropPoint},
				},
			},
		}
		_, err := addSegment(ctx, tx, params, req, req.Containers[0])
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "db from error")
	})

	t.Run("to_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		// First Get for "from" succeeds
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, record dalrecord.Record) error {
			c := record.Data().(*dbo4contactus.ContactDbo)
			c.Type = "company"
			c.Title = "From Company"
			c.CountryID = "IE"
			return nil
		}).Times(1)
		// Second Get for "to" fails
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db to error")).Times(1)

		req := dto4logist.AddSegmentsRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Containers: []dto4logist.SegmentContainerData{
				{ID: mocks4logist.Container1ID},
			},
			From: dto4logist.AddSegmentEndpoint{
				AddSegmentParty: dto4logist.AddSegmentParty{
					Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c_from_2", Role: dbo4logist.CounterpartyRoleDispatchPoint},
				},
			},
			To: dto4logist.AddSegmentEndpoint{
				AddSegmentParty: dto4logist.AddSegmentParty{
					Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c_to_2", Role: dbo4logist.CounterpartyRoleDropPoint},
				},
			},
		}
		_, err := addSegment(ctx, tx, params, req, req.Containers[0])
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "db to error")
	})

	t.Run("by_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		// Gets for "from" and "to" succeed
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, record dalrecord.Record) error {
			c := record.Data().(*dbo4contactus.ContactDbo)
			c.Type = "company"
			c.Title = "Company"
			c.CountryID = "IE"
			return nil
		}).Times(2)
		// Get for "by" fails
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db by error")).Times(1)

		req := dto4logist.AddSegmentsRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Containers: []dto4logist.SegmentContainerData{
				{ID: mocks4logist.Container1ID},
			},
			From: dto4logist.AddSegmentEndpoint{
				AddSegmentParty: dto4logist.AddSegmentParty{
					Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c_from_3", Role: dbo4logist.CounterpartyRoleDispatchPoint},
				},
			},
			To: dto4logist.AddSegmentEndpoint{
				AddSegmentParty: dto4logist.AddSegmentParty{
					Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c_to_3", Role: dbo4logist.CounterpartyRoleDropPoint},
				},
			},
			By: &dto4logist.AddSegmentParty{
				Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c_by_3", Role: dbo4logist.CounterpartyRoleTrucker},
			},
		}
		_, err := addSegment(ctx, tx, params, req, req.Containers[0])
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "db by error")
	})

	t.Run("addOrUpdateShippingPoints_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		// Gets for counterparties "from" and "to" succeed
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, record dalrecord.Record) error {
			c := record.Data().(*dbo4contactus.ContactDbo)
			c.Type = "company"
			c.Title = "Company"
			c.CountryID = "IE"
			return nil
		}).Times(2)
		// Get for shipping point fails
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db shipping point error")).Times(1)

		req := dto4logist.AddSegmentsRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Containers: []dto4logist.SegmentContainerData{
				{ID: mocks4logist.Container1ID},
			},
			From: dto4logist.AddSegmentEndpoint{
				AddSegmentParty: dto4logist.AddSegmentParty{
					Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c_from_4", Role: dbo4logist.CounterpartyRoleDispatchPoint},
				},
			},
			To: dto4logist.AddSegmentEndpoint{
				AddSegmentParty: dto4logist.AddSegmentParty{
					Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c_to_4", Role: dbo4logist.CounterpartyRoleDropPoint},
				},
			},
		}
		_, err := addSegment(ctx, tx, params, req, req.Containers[0])
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to add or update shipping points")
	})
}

func TestAddShippingPointsToOrderIfNeeded_ToEndpointFails(t *testing.T) {
	ctx := context.Background()
	mockCtrl := gomock.NewController(t)
	tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
	order := mocks4logist.ValidOrderWith3UnassignedContainers(t)

	// "from" shipping point already exists on the order:
	order.ShippingPoints = []*dbo4logist.OrderShippingPoint{
		{
			ID: "sp_from",
			Location: &dbo4logist.ShippingPointLocation{
				ContactID: "c_from",
			},
		},
	}
	segment := &dbo4logist.ContainerSegment{
		ContainerSegmentKey: dbo4logist.ContainerSegmentKey{
			From: dbo4logist.SegmentEndpoint{
				SegmentCounterparty: dbo4logist.SegmentCounterparty{ContactID: "c_from"},
			},
			To: dbo4logist.SegmentEndpoint{
				SegmentCounterparty: dbo4logist.SegmentCounterparty{ContactID: "c_to"},
			},
		},
	}
	// "to" Get fails
	tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db to location error"))

	_, _, err := addShippingPointsToOrderIfNeeded(ctx, tx, "space1", order, segment)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to add shipping point for segment endpoint 'to'")
}

func TestAddShippingPointToOrderIfNeeded_ValidationAndDbErrors(t *testing.T) {
	ctx := context.Background()

	t.Run("location_get_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db get location error"))
		order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
		_, err := addShippingPointToOrderIfNeeded(ctx, tx, "space1", order, "from", dbo4logist.SegmentCounterparty{
			ContactID: "loc1", Role: dbo4logist.CounterpartyRoleDispatchPoint,
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get location contact")
	})

	t.Run("location_validate_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Type = "" // invalid: missing type
			return nil
		})
		order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
		_, err := addShippingPointToOrderIfNeeded(ctx, tx, "space1", order, "from", dbo4logist.SegmentCounterparty{
			ContactID: "loc1", Role: dbo4logist.CounterpartyRoleDispatchPoint,
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "contact loaded from DB failed validation")
	})

	t.Run("parent_get_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Status = "active"
			c.Type = "location"
			c.Title = "Loc Title"
			c.ParentID = "p1"
			c.CountryID = "IE"
			c.CreatedAt = time.Now()
			c.CreatedBy = "u1"
			c.Address = &dbmodels.Address{CountryID: "IE", Lines: "Loc\nIE"}
			c.RelatedIDs = []string{"-"}
			return nil
		}).Times(1)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db get parent error")).Times(1)

		order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
		_, err := addShippingPointToOrderIfNeeded(ctx, tx, "space1", order, "from", dbo4logist.SegmentCounterparty{
			ContactID: "loc1", Role: dbo4logist.CounterpartyRoleDispatchPoint,
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get counterparty contact")
	})

	t.Run("parent_validate_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Status = "active"
			c.Type = "location"
			c.Title = "Loc Title"
			c.ParentID = "p1"
			c.CountryID = "IE"
			c.CreatedAt = time.Now()
			c.CreatedBy = "u1"
			c.Address = &dbmodels.Address{CountryID: "IE", Lines: "Loc\nIE"}
			c.RelatedIDs = []string{"-"}
			return nil
		}).Times(1)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Type = "" // invalid: missing type
			return nil
		}).Times(1)

		order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
		_, err := addShippingPointToOrderIfNeeded(ctx, tx, "space1", order, "from", dbo4logist.SegmentCounterparty{
			ContactID: "loc1", Role: dbo4logist.CounterpartyRoleDispatchPoint,
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "parent contact with ContactID=[p1] loaded from DB failed validation")
	})

	t.Run("receive_point_role", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Status = "active"
			c.Type = "location"
			c.Title = "Loc Title"
			c.ParentID = "p1"
			c.CountryID = "IE"
			c.CreatedAt = time.Now()
			c.CreatedBy = "u1"
			c.Address = &dbmodels.Address{CountryID: "IE", Lines: "Loc\nIE"}
			c.RelatedIDs = []string{"-"}
			return nil
		}).Times(1)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Status = "active"
			c.Type = "company"
			c.Title = "Parent Title"
			c.CountryID = "IE"
			c.CreatedAt = time.Now()
			c.CreatedBy = "u1"
			c.RelatedIDs = []string{"-"}
			return nil
		}).Times(1)

		order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
		sp, err := addShippingPointToOrderIfNeeded(ctx, tx, "space1", order, "to", dbo4logist.SegmentCounterparty{
			ContactID: "loc1", Role: dbo4logist.CounterpartyRoleReceivePoint,
		})
		require.NoError(t, err)
		require.NotNil(t, sp)
		assert.Equal(t, []dbo4logist.ShippingPointTask{dbo4logist.ShippingPointTaskUnload}, sp.Tasks)
	})
}

func TestAddCounterpartyToOrderIfNeeded_RemainingBranches(t *testing.T) {
	ctx := context.Background()

	t.Run("contact_get_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db contact get error"))
		order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
		_, err := addCounterpartyToOrderIfNeeded(ctx, tx, "space1", order, "from", dto4logist.AddSegmentEndpoint{
			AddSegmentParty: dto4logist.AddSegmentParty{
				Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c1", Role: dbo4logist.CounterpartyRoleDispatchPoint},
			},
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get dispatch_point contact")
	})

	t.Run("parent_get_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Type = "location"
			c.Title = "Loc Title"
			c.ParentID = "p1"
			c.CountryID = "IE"
			return nil
		}).Times(1)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db parent get error")).Times(1)

		order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
		_, err := addCounterpartyToOrderIfNeeded(ctx, tx, "space1", order, "from", dto4logist.AddSegmentEndpoint{
			AddSegmentParty: dto4logist.AddSegmentParty{
				Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c1", Role: dbo4logist.CounterpartyRoleDispatchPoint},
			},
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get parent contact")
	})

	t.Run("receive_point_role", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Type = "location"
			c.Title = "Loc Title"
			c.ParentID = "p1"
			c.CountryID = "IE"
			return nil
		}).Times(1)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Type = "company"
			c.Title = "Receiver Company"
			c.CountryID = "IE"
			return nil
		}).Times(1)

		order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
		changes, err := addCounterpartyToOrderIfNeeded(ctx, tx, "space1", order, "to", dto4logist.AddSegmentEndpoint{
			AddSegmentParty: dto4logist.AddSegmentParty{
				Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c1", Role: dbo4logist.CounterpartyRoleReceivePoint},
			},
		})
		require.NoError(t, err)
		assert.True(t, changes.Counterparties)
		_, parentCp := order.GetCounterpartyByRoleAndContactID(dbo4logist.CounterpartyRoleReceiver, "p1")
		require.NotNil(t, parentCp)
	})

	t.Run("unsupported_role_with_parent", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Type = "location"
			c.Title = "Loc Title"
			c.ParentID = "p1"
			c.CountryID = "IE"
			return nil
		}).Times(1)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Type = "company"
			c.Title = "Parent Title"
			c.CountryID = "IE"
			return nil
		}).Times(1)

		order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
		_, err := addCounterpartyToOrderIfNeeded(ctx, tx, "space1", order, "from", dto4logist.AddSegmentEndpoint{
			AddSegmentParty: dto4logist.AddSegmentParty{
				Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c1", Role: dbo4logist.CounterpartyRoleTrucker},
			},
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unexpectedely has non empty parentContactID")
	})

	t.Run("ref_number_propagation_to_dispatcher", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		// Location contact get:
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Type = "location"
			c.Title = "Dispatch Point"
			c.ParentID = "p1"
			c.CountryID = "IE"
			return nil
		}).Times(1)
		// Parent contact get:
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			c := r.Data().(*dbo4contactus.ContactDbo)
			c.Type = "company"
			c.Title = "Dispatcher Title"
			c.CountryID = "IE"
			return nil
		}).Times(1)

		order := mocks4logist.ValidOrderWith3UnassignedContainers(t)
		// Pre-seed the parent dispatcher counterparty with empty RefNumber
		order.Counterparties = append(order.Counterparties, &dbo4logist.OrderCounterparty{
			ContactID: "p1",
			Role:      dbo4logist.CounterpartyRoleDispatcher,
			Title:     "Dispatcher Title",
			CountryID: "IE",
			RefNumber: "",
		})

		changes, err := addCounterpartyToOrderIfNeeded(ctx, tx, "space1", order, "from", dto4logist.AddSegmentEndpoint{
			AddSegmentParty: dto4logist.AddSegmentParty{
				RefNumber:    "REF-DISPATCH-99",
				Counterparty: dbo4logist.SegmentCounterparty{ContactID: "c1", Role: dbo4logist.CounterpartyRoleDispatchPoint},
			},
		})
		require.NoError(t, err)
		assert.True(t, changes.Counterparties)
		_, parentCp := order.GetCounterpartyByRoleAndContactID(dbo4logist.CounterpartyRoleDispatcher, "p1")
		require.NotNil(t, parentCp)
		assert.Equal(t, "REF-DISPATCH-99", parentCp.RefNumber)
	})
}
