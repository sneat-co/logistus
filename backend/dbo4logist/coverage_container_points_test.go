package dbo4logist

import (
	"testing"

	"github.com/dal-go/record/update"
	"github.com/stretchr/testify/assert"
)

func validContainerPoint(containerID, spID string) *ContainerPoint {
	return &ContainerPoint{
		ContainerID:     containerID,
		ShippingPointID: spID,
		ShippingPointBase: ShippingPointBase{
			Status:       ShippingPointStatusPending,
			FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
		},
	}
}

func TestWithContainerPoints_Updates_Cov(t *testing.T) {
	empty := &WithContainerPoints{}
	updates := empty.Updates()
	assert.Len(t, updates, 1)
	assert.Equal(t, update.DeleteField, updates[0].Value())

	nonEmpty := &WithContainerPoints{ContainerPoints: []*ContainerPoint{validContainerPoint("C1", "SP1")}}
	updates = nonEmpty.Updates()
	assert.Len(t, updates, 1)
	assert.NotEqual(t, update.DeleteField, updates[0].Value())
}

func TestWithContainerPoints_Validate_Panics_Cov(t *testing.T) {
	v := &WithContainerPoints{}
	assert.Panics(t, func() { _ = v.Validate() })
}

func TestWithContainerPoints_validateOrder_Cov(t *testing.T) {
	order := OrderDbo{
		WithOrderContainers: WithOrderContainers{Containers: []*OrderContainer{
			{ID: "C1", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft}},
		}},
		WithShippingPoints: WithShippingPoints{ShippingPoints: []*OrderShippingPoint{
			{ID: "SP1"},
		}},
	}

	t.Run("valid", func(t *testing.T) {
		v := &WithContainerPoints{ContainerPoints: []*ContainerPoint{validContainerPoint("C1", "SP1")}}
		assert.NoError(t, v.validateOrder(order))
	})

	t.Run("invalid_point", func(t *testing.T) {
		v := &WithContainerPoints{ContainerPoints: []*ContainerPoint{{ContainerID: "C1"}}} // missing shippingPointID
		assert.Error(t, v.validateOrder(order))
	})

	t.Run("duplicate_points", func(t *testing.T) {
		v := &WithContainerPoints{ContainerPoints: []*ContainerPoint{
			validContainerPoint("C1", "SP1"),
			validContainerPoint("C1", "SP1"),
		}}
		assert.Error(t, v.validateOrder(order))
	})

	t.Run("container_not_found", func(t *testing.T) {
		v := &WithContainerPoints{ContainerPoints: []*ContainerPoint{validContainerPoint("CX", "SP1")}}
		assert.Error(t, v.validateOrder(order))
	})

	t.Run("shipping_point_not_found", func(t *testing.T) {
		v := &WithContainerPoints{ContainerPoints: []*ContainerPoint{validContainerPoint("C1", "SPX")}}
		assert.Error(t, v.validateOrder(order))
	})

	t.Run("arrival_trucker_not_found", func(t *testing.T) {
		cp := validContainerPoint("C1", "SP1")
		cp.Arrival = &ContainerEndpoint{ByContactID: "unknown-trucker"}
		v := &WithContainerPoints{ContainerPoints: []*ContainerPoint{cp}}
		assert.Error(t, v.validateOrder(order))
	})

	t.Run("arrival_trucker_found", func(t *testing.T) {
		orderWithTrucker := order
		orderWithTrucker.WithCounterparties = WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "t1", Role: CounterpartyRoleTrucker, CountryID: "US", Title: "Trucker 1"},
		}}
		cp := validContainerPoint("C1", "SP1")
		cp.Arrival = &ContainerEndpoint{ByContactID: "t1"}
		cp.Departure = &ContainerEndpoint{ByContactID: "t1"}
		v := &WithContainerPoints{ContainerPoints: []*ContainerPoint{cp}}
		assert.NoError(t, v.validateOrder(orderWithTrucker))
	})

	t.Run("overlapping_scheduled_dates", func(t *testing.T) {
		p1 := validContainerPoint("C1", "SP1")
		p1.Arrival = &ContainerEndpoint{ScheduledDate: "2023-01-01"}
		p1.Departure = &ContainerEndpoint{ScheduledDate: "2023-01-10"}
		p2 := validContainerPoint("C1", "SP2")
		p2.Arrival = &ContainerEndpoint{ScheduledDate: "2023-01-05"} // inside p1 window
		p2.Departure = &ContainerEndpoint{ScheduledDate: "2023-01-20"}
		orderWith2 := order
		orderWith2.WithShippingPoints = WithShippingPoints{ShippingPoints: []*OrderShippingPoint{{ID: "SP1"}, {ID: "SP2"}}}
		v := &WithContainerPoints{ContainerPoints: []*ContainerPoint{p1, p2}}
		assert.Error(t, v.validateOrder(orderWith2))
	})
}

func TestWithContainerPoints_GetContainerPoint_Cov(t *testing.T) {
	cp := validContainerPoint("C1", "SP1")
	v := &WithContainerPoints{ContainerPoints: []*ContainerPoint{cp}}

	assert.Same(t, cp, v.GetContainerPoint("C1", "SP1"))
	assert.Nil(t, v.GetContainerPoint("C1", "SPX"))

	assert.Panics(t, func() { v.GetContainerPoint("", "SP1") })
	assert.Panics(t, func() { v.GetContainerPoint("C1", "") })

	nilP := &WithContainerPoints{ContainerPoints: []*ContainerPoint{nil}}
	assert.Panics(t, func() { nilP.GetContainerPoint("C1", "SP1") })
}

func TestWithContainerPoints_RemoveByShippingPointID_Cov(t *testing.T) {
	v := &WithContainerPoints{ContainerPoints: []*ContainerPoint{
		validContainerPoint("C1", "SP1"),
		validContainerPoint("C1", "SP2"),
	}}
	remaining := v.RemoveContainerPointsByShippingPointID("SP1")
	assert.Len(t, remaining, 1)
	assert.Equal(t, "SP2", remaining[0].ShippingPointID)
}

func TestWithContainerPoints_RemoveByContainerID_Cov(t *testing.T) {
	v := &WithContainerPoints{ContainerPoints: []*ContainerPoint{
		validContainerPoint("C1", "SP1"),
		validContainerPoint("C2", "SP1"),
	}}
	remaining := v.RemoveContainerPointsByContainerID("C1")
	assert.Len(t, remaining, 1)
	assert.Equal(t, "C2", remaining[0].ContainerID)
}
