package dbo4logist

import (
	"testing"

	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/stretchr/testify/assert"
)

func TestNewOrderKey_Cov(t *testing.T) {
	key := NewOrderKey("space1", "order1")
	assert.NotNil(t, key)
	assert.Equal(t, "order1", key.ID)

	assert.Panics(t, func() { NewOrderKey("", "order1") })
	assert.Panics(t, func() { NewOrderKey("space1", "") })
}

func TestNewOrder_Cov(t *testing.T) {
	order := NewOrder("space1", "order1")
	assert.Equal(t, "order1", order.ID)
	assert.Equal(t, "space1:order1", order.FullID)
	assert.NotNil(t, order.Dto)
	assert.NotNil(t, order.Key)
	assert.NotNil(t, order.Record)
}

func TestGetOrderFullShortID_Cov(t *testing.T) {
	assert.Equal(t, "s1:o1", getOrderFullShortID(coretypes.SpaceID("s1"), "o1"))
}

func TestNewOrderWithData_Cov(t *testing.T) {
	dto := &OrderDbo{}
	order := NewOrderWithData("space1", "order1", dto)
	assert.Equal(t, "order1", order.ID)
	assert.Same(t, dto, order.Dto)
	assert.NotNil(t, order.Key)
	assert.NotNil(t, order.Record)
}
