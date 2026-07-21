package dbo4logist

import (
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/sneat-go-core/coretypes"
)

// Order is a context for an order
type Order struct {
	dalrecord.WithID[string]
	Dto *OrderDbo
}

// NewOrderKey create new order key
func NewOrderKey(spaceID coretypes.SpaceID, orderID string) *dalrecord.Key {
	if spaceID == "" {
		panic("spaceID is empty")
	}
	if orderID == "" {
		panic("orderID is empty")
	}
	logistSpaceKey := newLogistSpaceKey(spaceID)
	return dalrecord.NewKeyWithParentAndID(logistSpaceKey, OrdersCollection, orderID)
}

// NewOrder creates new order context
func NewOrder(spaceID coretypes.SpaceID, orderID string) (order Order) {
	key := NewOrderKey(spaceID, orderID)
	dto := new(OrderDbo)
	order.ID = orderID
	order.FullID = getOrderFullShortID(spaceID, orderID)
	order.Key = key
	order.Dto = dto
	order.Record = dalrecord.NewRecordWithData(key, dto)
	return
}

func getOrderFullShortID(spaceID coretypes.SpaceID, orderID string) string {
	return string(spaceID) + ":" + orderID
}

func NewOrderWithData(spaceID coretypes.SpaceID, orderID string, dto *OrderDbo) (order Order) {
	key := NewOrderKey(spaceID, orderID)
	order.ID = orderID
	order.Key = key
	order.Dto = dto
	order.Record = dalrecord.NewRecordWithData(key, dto)
	return
}
