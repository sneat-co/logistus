package dbo4logist

import (
	"testing"

	"github.com/dal-go/record/update"
	"github.com/stretchr/testify/assert"
)

func TestOrderContainerBase_String_Cov(t *testing.T) {
	v := OrderContainerBase{Type: ContainerType20ft, Number: "N1"}
	s := v.String()
	assert.Contains(t, s, "20ft")
	assert.Contains(t, s, "N1")
}

func TestOrderContainerBase_Validate_Cov(t *testing.T) {
	tests := []struct {
		name    string
		v       OrderContainerBase
		wantErr bool
	}{
		{"valid_known_type", OrderContainerBase{Type: ContainerType40ft}, false},
		{"unknown_literal", OrderContainerBase{Type: "unknown"}, false},
		{"empty_type", OrderContainerBase{Type: ""}, true},
		{"untrimmed_type", OrderContainerBase{Type: " 20ft"}, true},
		{"unsupported_type", OrderContainerBase{Type: "99ft"}, true},
		{"untrimmed_number", OrderContainerBase{Type: ContainerType20ft, Number: " N1 "}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.v.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestOrderContainer_String_Cov(t *testing.T) {
	v := OrderContainer{ID: "C1", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft, Number: "N1"}}
	s := v.String()
	assert.Contains(t, s, "C1")
	assert.Contains(t, s, "20ft")
	assert.Contains(t, s, "N1")
}

func TestOrderContainer_Validate_Cov(t *testing.T) {
	tests := []struct {
		name    string
		v       OrderContainer
		wantErr bool
	}{
		{"valid", OrderContainer{ID: "C1", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft}}, false},
		{"missing_id", OrderContainer{ID: "", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft}}, true},
		{"untrimmed_id", OrderContainer{ID: " C1 ", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft}}, true},
		{"bad_base", OrderContainer{ID: "C1", OrderContainerBase: OrderContainerBase{Type: "bad"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.v.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestWithOrderContainers_Validate_Cov(t *testing.T) {
	tests := []struct {
		name    string
		v       WithOrderContainers
		wantErr bool
	}{
		{"empty", WithOrderContainers{}, false},
		{"valid_two", WithOrderContainers{Containers: []*OrderContainer{
			{ID: "C1", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft, Number: "N1"}},
			{ID: "C2", OrderContainerBase: OrderContainerBase{Type: ContainerType40ft, Number: "N2"}},
		}}, false},
		{"invalid_child", WithOrderContainers{Containers: []*OrderContainer{
			{ID: "", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft}},
		}}, true},
		{"duplicate_id", WithOrderContainers{Containers: []*OrderContainer{
			{ID: "C1", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft}},
			{ID: "C1", OrderContainerBase: OrderContainerBase{Type: ContainerType40ft}},
		}}, true},
		{"duplicate_number", WithOrderContainers{Containers: []*OrderContainer{
			{ID: "C1", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft, Number: "N1"}},
			{ID: "C2", OrderContainerBase: OrderContainerBase{Type: ContainerType40ft, Number: "N1"}},
		}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.v.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestWithOrderContainers_Updates_Cov(t *testing.T) {
	empty := WithOrderContainers{}
	updates := empty.Updates()
	assert.Len(t, updates, 1)
	assert.Equal(t, update.DeleteField, updates[0].Value())

	nonEmpty := WithOrderContainers{Containers: []*OrderContainer{{ID: "C1"}}}
	updates = nonEmpty.Updates()
	assert.Len(t, updates, 1)
	assert.NotEqual(t, update.DeleteField, updates[0].Value())
}

func TestWithOrderContainers_GenerateRandomContainerID_Cov(t *testing.T) {
	v := WithOrderContainers{Containers: []*OrderContainer{{ID: "C1"}, {ID: "C2"}}}
	id := v.GenerateRandomContainerID()
	assert.NotEmpty(t, id)
	// Generated ID should not collide with existing ones (length 2 random IDs).
	for _, c := range v.Containers {
		assert.NotEqual(t, c.ID, id)
	}
}

func TestWithOrderContainers_validateOrder_Cov(t *testing.T) {
	order := OrderDbo{
		WithOrderContainers: WithOrderContainers{Containers: []*OrderContainer{
			{ID: "C1", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft}},
		}},
		WithContainerPoints: WithContainerPoints{ContainerPoints: []*ContainerPoint{
			{ContainerID: "C1", ShippingPointID: "SP1"},
		}},
	}
	order.ContainerPoints[0].ToLoad = &FreightLoad{NumberOfPallets: 2, GrossWeightKg: 100, VolumeM3: 5}
	order.ContainerPoints[0].ToUnload = &FreightLoad{NumberOfPallets: 1, GrossWeightKg: 50, VolumeM3: 2}
	assert.NoError(t, order.WithOrderContainers.validateOrder(order))

	// invalid container makes validateOrder fail
	bad := OrderDbo{WithOrderContainers: WithOrderContainers{Containers: []*OrderContainer{{ID: ""}}}}
	assert.Error(t, bad.WithOrderContainers.validateOrder(bad))
}
