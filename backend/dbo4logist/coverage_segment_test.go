package dbo4logist

import (
	"testing"

	"github.com/dal-go/record/update"
	"github.com/stretchr/testify/assert"
)

func TestSegmentDates_Validate_Cov(t *testing.T) {
	tests := []struct {
		name    string
		v       SegmentDates
		wantErr bool
	}{
		{"empty", SegmentDates{}, false},
		{"valid", SegmentDates{Departs: "2023-01-01", Arrives: "2023-01-02"}, false},
		{"bad_departs", SegmentDates{Departs: "bad"}, true},
		{"bad_arrives", SegmentDates{Arrives: "bad"}, true},
		{"arrives_before_departs", SegmentDates{Departs: "2023-01-05", Arrives: "2023-01-01"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr {
				assert.Error(t, tt.v.Validate())
			} else {
				assert.NoError(t, tt.v.Validate())
			}
		})
	}
}

func TestSegmentCounterparty_Validate_Cov(t *testing.T) {
	assert.NoError(t, SegmentCounterparty{ContactID: "c1", Role: CounterpartyRoleTrucker}.Validate())
	assert.Error(t, SegmentCounterparty{Role: CounterpartyRoleTrucker}.Validate()) // missing contactID
	assert.Error(t, SegmentCounterparty{ContactID: "c1"}.Validate())               // missing role
	assert.Error(t, SegmentCounterparty{ContactID: "c1", Role: "bad-role"}.Validate())
}

func TestSegmentEndpoint_Validate_Cov(t *testing.T) {
	assert.NoError(t, SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "c1", Role: CounterpartyRoleTrucker}}.Validate())
	// dispatch point requires shippingPointID
	assert.Error(t, SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "c1", Role: CounterpartyRoleDispatchPoint}}.Validate())
	assert.NoError(t, SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "c1", Role: CounterpartyRoleDispatchPoint}, ShippingPointID: "SP1"}.Validate())
	// bad underlying counterparty
	assert.Error(t, SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{Role: CounterpartyRoleTrucker}}.Validate())
}

func TestSegmentsFilter_Validate_Cov(t *testing.T) {
	assert.NoError(t, SegmentsFilter{}.Validate())
	assert.Error(t, SegmentsFilter{ByContactID: " bad "}.Validate())
}

func TestContainerSegmentKey_String_Cov(t *testing.T) {
	k := ContainerSegmentKey{
		ContainerID: "C1",
		From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "f1", Role: CounterpartyRoleTrucker}},
		To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "t1", Role: CounterpartyRoleTrucker}},
	}
	s := k.String()
	assert.Contains(t, s, "C1")
	assert.Contains(t, s, "f1")
	assert.Contains(t, s, "t1")
}

func TestContainerSegmentKey_Validate_Cov(t *testing.T) {
	valid := ContainerSegmentKey{
		ContainerID: "C1",
		From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "f1", Role: CounterpartyRoleTrucker}},
		To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "t1", Role: CounterpartyRoleTrucker}},
	}
	assert.NoError(t, valid.Validate())

	sameContact := valid
	sameContact.To.ContactID = "f1"
	assert.Error(t, sameContact.Validate())

	badFrom := valid
	badFrom.From = SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{Role: CounterpartyRoleTrucker}}
	assert.Error(t, badFrom.Validate())

	// An empty ContainerID must be rejected (previously passed due to swapped
	// validateContainerID arguments).
	emptyContainerID := valid
	emptyContainerID.ContainerID = ""
	assert.Error(t, emptyContainerID.Validate())
}

func TestContainerSegment_Validate_Cov(t *testing.T) {
	base := ContainerSegment{ContainerSegmentKey: ContainerSegmentKey{
		ContainerID: "C1",
		From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "f1", Role: CounterpartyRoleTrucker}},
		To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "t1", Role: CounterpartyRoleTrucker}},
	}}
	assert.NoError(t, base.Validate())

	withDates := base
	withDates.Dates = &SegmentDates{Departs: "2023-01-01", Arrives: "2023-01-02"}
	assert.NoError(t, withDates.Validate())

	withBadDates := base
	withBadDates.Dates = &SegmentDates{Departs: "bad"}
	assert.Error(t, withBadDates.Validate())

	badKey := base
	badKey.To.ContactID = "f1"
	assert.Error(t, badKey.Validate())
}

func segKey(containerID, fromID, toID string) ContainerSegmentKey {
	return ContainerSegmentKey{
		ContainerID: containerID,
		From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: fromID, Role: CounterpartyRoleTrucker}},
		To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: toID, Role: CounterpartyRoleTrucker}},
	}
}

func TestWithSegments_Validate_Cov(t *testing.T) {
	valid := WithSegments{Segments: []*ContainerSegment{
		{ContainerSegmentKey: segKey("C1", "f1", "t1")},
		{ContainerSegmentKey: segKey("C1", "f2", "t2")},
	}}
	assert.NoError(t, valid.Validate())

	dup := WithSegments{Segments: []*ContainerSegment{
		{ContainerSegmentKey: segKey("C1", "f1", "t1")},
		{ContainerSegmentKey: segKey("C1", "f1", "t1")},
	}}
	assert.Error(t, dup.Validate())

	invalid := WithSegments{Segments: []*ContainerSegment{
		{ContainerSegmentKey: segKey("C1", "f1", "f1")}, // from == to
	}}
	assert.Error(t, invalid.Validate())
}

func TestWithSegments_Updates_Cov(t *testing.T) {
	empty := WithSegments{}
	updates := empty.Updates()
	assert.Len(t, updates, 1)
	assert.Equal(t, update.DeleteField, updates[0].Value())

	nonEmpty := WithSegments{Segments: []*ContainerSegment{{ContainerSegmentKey: segKey("C1", "f1", "t1")}}}
	updates = nonEmpty.Updates()
	assert.Len(t, updates, 1)
	assert.NotEqual(t, update.DeleteField, updates[0].Value())
}

func TestWithSegments_DeleteSegments_Cov(t *testing.T) {
	s1 := &ContainerSegment{ContainerSegmentKey: segKey("C1", "f1", "t1")}
	s2 := &ContainerSegment{ContainerSegmentKey: segKey("C1", "f2", "t2")}
	v := WithSegments{Segments: []*ContainerSegment{s1, s2}}
	remaining := v.DeleteSegments([]*ContainerSegment{s1})
	// s2 doesn't match s1's key, so it's kept.
	assert.Contains(t, remaining, s2)
}

func TestWithSegments_GetSegmentsByFilter_Cov(t *testing.T) {
	s1 := &ContainerSegment{ContainerSegmentKey: ContainerSegmentKey{
		ContainerID: "C1",
		From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "f1", Role: CounterpartyRoleTrucker}, ShippingPointID: "SPA"},
		To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "t1", Role: CounterpartyRoleTrucker}, ShippingPointID: "SPB"},
	}, ByContactID: "by1"}
	s2 := &ContainerSegment{ContainerSegmentKey: segKey("C2", "f2", "t2")}
	v := WithSegments{Segments: []*ContainerSegment{s1, s2}}

	assert.Len(t, v.GetSegmentsByFilter(SegmentsFilter{}), 2)
	assert.Equal(t, []*ContainerSegment{s1}, v.GetSegmentsByFilter(SegmentsFilter{ContainerIDs: []string{"C1"}}))
	assert.Equal(t, []*ContainerSegment{s1}, v.GetSegmentsByFilter(SegmentsFilter{FromShippingPointID: "SPA"}))
	assert.Equal(t, []*ContainerSegment{s1}, v.GetSegmentsByFilter(SegmentsFilter{ToShippingPointID: "SPB"}))
	assert.Equal(t, []*ContainerSegment{s1}, v.GetSegmentsByFilter(SegmentsFilter{ByContactID: "by1"}))
	assert.Empty(t, v.GetSegmentsByFilter(SegmentsFilter{ContainerIDs: []string{"CX"}}))
}

func TestWithSegments_GetSegmentByKey_Cov(t *testing.T) {
	s1 := &ContainerSegment{ContainerSegmentKey: ContainerSegmentKey{
		ContainerID: "C1",
		From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "f1", Role: CounterpartyRoleTrucker}, ShippingPointID: "SPA"},
		To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "t1", Role: CounterpartyRoleTrucker}, ShippingPointID: "SPB"},
	}}
	v := WithSegments{Segments: []*ContainerSegment{s1}}

	// match by full key
	assert.Same(t, s1, v.GetSegmentByKey(s1.ContainerSegmentKey))

	// match by From.ShippingPointID
	assert.Same(t, s1, v.GetSegmentByKey(ContainerSegmentKey{
		ContainerID: "C1",
		From:        SegmentEndpoint{ShippingPointID: "SPA"},
	}))

	// match by To.ShippingPointID
	assert.Same(t, s1, v.GetSegmentByKey(ContainerSegmentKey{
		ContainerID: "C1",
		To:          SegmentEndpoint{ShippingPointID: "SPB"},
	}))

	// no match: wrong container
	assert.Nil(t, v.GetSegmentByKey(ContainerSegmentKey{ContainerID: "CX", From: SegmentEndpoint{ShippingPointID: "SPA"}}))

	// panic on empty container id
	assert.Panics(t, func() { v.GetSegmentByKey(ContainerSegmentKey{}) })
}

func buildSegmentValidationOrder() OrderDbo {
	cp := &ContainerPoint{
		ContainerID:     "C1",
		ShippingPointID: "SP1",
		ContainerEndpoints: ContainerEndpoints{
			Departure: &ContainerEndpoint{ScheduledDate: "2023-01-01"},
		},
		ShippingPointBase: ShippingPointBase{
			Status:       ShippingPointStatusPending,
			FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
		},
	}
	cp2 := &ContainerPoint{
		ContainerID:     "C1",
		ShippingPointID: "SP2",
		ContainerEndpoints: ContainerEndpoints{
			Arrival: &ContainerEndpoint{ScheduledDate: "2023-01-05"},
		},
		ShippingPointBase: ShippingPointBase{
			Status:       ShippingPointStatusPending,
			FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
		},
	}
	return OrderDbo{
		OrderBase: OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "f1", Role: CounterpartyRoleDispatchPoint, CountryID: "US", Title: "From"},
			{ContactID: "t1", Role: CounterpartyRoleReceivePoint, CountryID: "US", Title: "To"},
		}}},
		WithOrderContainers: WithOrderContainers{Containers: []*OrderContainer{
			{ID: "C1", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft}},
		}},
		WithShippingPoints: WithShippingPoints{ShippingPoints: []*OrderShippingPoint{
			{ID: "SP1"}, {ID: "SP2"},
		}},
		WithContainerPoints: WithContainerPoints{ContainerPoints: []*ContainerPoint{cp, cp2}},
	}
}

func TestWithSegments_validateOrder_Cov(t *testing.T) {
	order := buildSegmentValidationOrder()

	t.Run("valid", func(t *testing.T) {
		seg := &ContainerSegment{
			ContainerSegmentKey: ContainerSegmentKey{
				ContainerID: "C1",
				From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "f1", Role: CounterpartyRoleDispatchPoint}, ShippingPointID: "SP1"},
				To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "t1", Role: CounterpartyRoleReceivePoint}, ShippingPointID: "SP2"},
			},
			Dates: &SegmentDates{Departs: "2023-01-01", Arrives: "2023-01-05"},
		}
		v := WithSegments{Segments: []*ContainerSegment{seg}}
		assert.NoError(t, v.validateOrder(order))
	})

	t.Run("container_not_in_order", func(t *testing.T) {
		seg := &ContainerSegment{ContainerSegmentKey: ContainerSegmentKey{
			ContainerID: "CX",
			From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "f1", Role: CounterpartyRoleDispatchPoint}, ShippingPointID: "SP1"},
			To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "t1", Role: CounterpartyRoleReceivePoint}, ShippingPointID: "SP2"},
		}}
		v := WithSegments{Segments: []*ContainerSegment{seg}}
		assert.Error(t, v.validateOrder(order))
	})

	t.Run("counterparty_not_in_order", func(t *testing.T) {
		seg := &ContainerSegment{ContainerSegmentKey: ContainerSegmentKey{
			ContainerID: "C1",
			From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "unknown", Role: CounterpartyRoleDispatchPoint}, ShippingPointID: "SP1"},
			To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "t1", Role: CounterpartyRoleReceivePoint}, ShippingPointID: "SP2"},
		}}
		v := WithSegments{Segments: []*ContainerSegment{seg}}
		assert.Error(t, v.validateOrder(order))
	})

	t.Run("dates_mismatch", func(t *testing.T) {
		seg := &ContainerSegment{
			ContainerSegmentKey: ContainerSegmentKey{
				ContainerID: "C1",
				From:        SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "f1", Role: CounterpartyRoleDispatchPoint}, ShippingPointID: "SP1"},
				To:          SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "t1", Role: CounterpartyRoleReceivePoint}, ShippingPointID: "SP2"},
			},
			Dates: &SegmentDates{Departs: "2099-12-31", Arrives: "2023-01-05"}, // departs mismatch
		}
		v := WithSegments{Segments: []*ContainerSegment{seg}}
		assert.Error(t, v.validateOrder(order))
	})
}

func TestValidateSegmentEndpoint_PortRole_Cov(t *testing.T) {
	order := OrderDbo{
		OrderBase: OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "port1", Role: CounterpartyRolePortFrom, CountryID: "US", Title: "Port"},
		}}},
	}
	seg := &ContainerSegment{ContainerSegmentKey: ContainerSegmentKey{ContainerID: "C1"}}

	// port role should NOT reference a shipping point
	good := SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "port1", Role: CounterpartyRolePortFrom}}
	assert.NoError(t, validateSegmentEndpoint(order, seg, "from", good))

	bad := SegmentEndpoint{SegmentCounterparty: SegmentCounterparty{ContactID: "port1", Role: CounterpartyRolePortFrom}, ShippingPointID: "SP1"}
	assert.Error(t, validateSegmentEndpoint(order, seg, "from", bad))
}
