package facade4logist

import (
	"testing"

	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/stretchr/testify/assert"
)

func TestDeleteOrderCounterparty(t *testing.T) {
	origRunOrderWorker := RunOrderWorker
	defer func() { RunOrderWorker = origRunOrderWorker }()

	RunOrderWorker = func(ctx facade.ContextWithUser, request dto4logist.OrderRequest, worker orderWorker) (err error) {
		return worker(ctx, nil, &OrderWorkerParams{Order: dbo4logist.Order{Dto: &dbo4logist.OrderDbo{}}})
	}

	request := dto4logist.DeleteOrderCounterpartyRequest{
		OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
		Role:         dbo4logist.CounterpartyRoleTrucker,
		ContactID:    "c1",
	}
	err := DeleteOrderCounterparty(nil, request)
	assert.Nil(t, err)
}

func Test_deleteOrderCounterpartyTxWorker(t *testing.T) {
	orderDto := &dbo4logist.OrderDbo{
		WithOrderContacts: dbo4logist.WithOrderContacts{
			Contacts: []*dbo4logist.OrderContact{
				{ID: "contact1"},
			},
		},
		OrderBase: dbo4logist.OrderBase{
			WithCounterparties: dbo4logist.WithCounterparties{
				Counterparties: []*dbo4logist.OrderCounterparty{
					{Role: dbo4logist.CounterpartyRoleTrucker, ContactID: "contact1"},
				},
			},
		},
	}
	params := &OrderWorkerParams{
		Order: dbo4logist.Order{Dto: orderDto},
	}

	request := dto4logist.DeleteOrderCounterpartyRequest{
		Role:      dbo4logist.CounterpartyRoleTrucker,
		ContactID: "contact1",
	}

	err := deleteOrderCounterpartyTxWorker(params, request)
	assert.Nil(t, err)
	assert.Empty(t, orderDto.Counterparties)
	assert.Empty(t, orderDto.Contacts)
	assert.True(t, params.Changed.Counterparties)
	assert.True(t, params.Changed.Contacts)
}

func Test_deleteOrderCounterpartyTxWorker_DispatchPoint(t *testing.T) {
	orderDto := &dbo4logist.OrderDbo{
		WithOrderContacts: dbo4logist.WithOrderContacts{
			Contacts: []*dbo4logist.OrderContact{
				{ID: "dp1"},
			},
		},
		OrderBase: dbo4logist.OrderBase{
			WithCounterparties: dbo4logist.WithCounterparties{
				Counterparties: []*dbo4logist.OrderCounterparty{
					{Role: dbo4logist.CounterpartyRoleDispatchPoint, ContactID: "dp1"},
				},
			},
		},
		WithShippingPoints: dbo4logist.WithShippingPoints{
			ShippingPoints: []*dbo4logist.OrderShippingPoint{
				{
					ID: "sp1",
					Location: &dbo4logist.ShippingPointLocation{
						ContactID: "dp1",
					},
					Counterparty: dbo4logist.ShippingPointCounterparty{
						ContactID: "disp1",
					},
				},
				{
					ID: "sp2",
					Location: &dbo4logist.ShippingPointLocation{
						ContactID: "other",
					},
					Counterparty: dbo4logist.ShippingPointCounterparty{
						ContactID: "other",
					},
				},
			},
		},
		WithContainerPoints: dbo4logist.WithContainerPoints{
			ContainerPoints: []*dbo4logist.ContainerPoint{
				{ContainerID: "c1", ShippingPointID: "sp1"},
				{ContainerID: "c1", ShippingPointID: "sp2"},
			},
		},
		WithSegments: dbo4logist.WithSegments{
			Segments: []*dbo4logist.ContainerSegment{
				{
					ContainerSegmentKey: dbo4logist.ContainerSegmentKey{
						ContainerID: "c1",
						From:        dbo4logist.SegmentEndpoint{ShippingPointID: "sp1"},
						To:          dbo4logist.SegmentEndpoint{ShippingPointID: "sp2"},
					},
				},
			},
		},
	}
	params := &OrderWorkerParams{
		Order: dbo4logist.Order{Dto: orderDto},
	}

	request := dto4logist.DeleteOrderCounterpartyRequest{
		Role:      dbo4logist.CounterpartyRoleDispatchPoint,
		ContactID: "dp1",
	}

	err := deleteOrderCounterpartyTxWorker(params, request)
	assert.NoError(t, err)
	assert.True(t, params.Changed.ShippingPoints)
	assert.True(t, params.Changed.ContainerPoints)
	assert.True(t, params.Changed.Segments)
	assert.Equal(t, 1, len(orderDto.ShippingPoints))
	assert.Equal(t, "sp2", orderDto.ShippingPoints[0].ID)
	assert.Equal(t, 1, len(orderDto.ContainerPoints))
	assert.Equal(t, "sp2", orderDto.ContainerPoints[0].ShippingPointID)
	assert.Empty(t, orderDto.Segments)
}

func Test_deleteCounterpartyAndChildren_PanicsAndFiltering(t *testing.T) {
	params := &OrderWorkerParams{
		Order: dbo4logist.Order{Dto: &dbo4logist.OrderDbo{}},
	}
	assert.Panics(t, func() {
		deleteCounterpartyAndChildren(params, "invalid_role", "c1")
	})
	assert.Panics(t, func() {
		deleteCounterpartyAndChildren(params, dbo4logist.CounterpartyRoleDispatcher, "")
	})

	orderDto := &dbo4logist.OrderDbo{
		OrderBase: dbo4logist.OrderBase{
			WithCounterparties: dbo4logist.WithCounterparties{
				Counterparties: []*dbo4logist.OrderCounterparty{
					{Role: dbo4logist.CounterpartyRoleDispatcher, ContactID: "disp1"},
				},
			},
		},
		WithShippingPoints: dbo4logist.WithShippingPoints{
			ShippingPoints: []*dbo4logist.OrderShippingPoint{
				{
					ID: "sp1",
					Counterparty: dbo4logist.ShippingPointCounterparty{
						ContactID: "disp1",
					},
				},
			},
		},
		WithContainerPoints: dbo4logist.WithContainerPoints{
			ContainerPoints: []*dbo4logist.ContainerPoint{
				{ContainerID: "c1", ShippingPointID: "sp1"},
			},
		},
	}
	params2 := &OrderWorkerParams{
		Order: dbo4logist.Order{Dto: orderDto},
	}
	deleteCounterpartyAndChildren(params2, dbo4logist.CounterpartyRoleDispatcher, "disp1")
	assert.True(t, params2.Changed.ContainerPoints)
	assert.Empty(t, orderDto.ContainerPoints)
}
