package dbo4logist

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestOrderDbo_KeyHelpers_Cov(t *testing.T) {
	assert.Equal(t, "", getRefNumberKey(""))
	assert.Equal(t, "refNumber=R1", getRefNumberKey("R1"))
	assert.Equal(t, "country=US", getCountryKey("US"))
}

func TestOrderDbo_UpdateKeys_Cov(t *testing.T) {
	order := &OrderDbo{
		OrderBase: OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer", RefNumber: "R1"},
		}}},
	}
	order.UpdateKeys()
	assert.Contains(t, order.Keys, "contact=c1")
	assert.Contains(t, order.Keys, "country=US")
	assert.Contains(t, order.Keys, "refNumber=R1")
	assert.Contains(t, order.Keys, "country=US&contact=c1")
	assert.Contains(t, order.Keys, "country=US&refNumber=R1")
	assert.Contains(t, order.Keys, "contact=c1&refNumber=R1")
}

func TestOrderDbo_UpdateKeys_NoRefNumber_Cov(t *testing.T) {
	order := &OrderDbo{
		OrderBase: OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer"},
		}}},
	}
	order.UpdateKeys()
	assert.Contains(t, order.Keys, "contact=c1")
	for _, k := range order.Keys {
		assert.NotContains(t, k, "refNumber=")
	}
}

func TestOrderDbo_UpdateDates_Cov(t *testing.T) {
	order := &OrderDbo{
		WithShippingPoints: WithShippingPoints{ShippingPoints: []*OrderShippingPoint{
			{ID: "SP1", ScheduledStartDate: "2023-01-01", ScheduledEndDate: "2023-01-05"},
			{ID: "SP2", ScheduledStartDate: "2023-01-01"}, // duplicate start date should not be added twice
		}},
	}
	order.UpdateDates()
	assert.Contains(t, order.Dates, "2023-01-01")
	assert.Contains(t, order.Dates, "2023-01-05")
	// Count of "2023-01-01" should be exactly 1.
	count := 0
	for _, d := range order.Dates {
		if d == "2023-01-01" {
			count++
		}
	}
	assert.Equal(t, 1, count)
}

func TestOrderDbo_UpdateCalculatedFields_Cov(t *testing.T) {
	order := &OrderDbo{
		OrderBase: OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer"},
		}}},
		WithShippingPoints: WithShippingPoints{ShippingPoints: []*OrderShippingPoint{
			{ID: "SP1", ScheduledStartDate: "2023-01-01"},
		}},
	}
	order.UpdateCalculatedFields()
	assert.Contains(t, order.Keys, "contact=c1")
	assert.Contains(t, order.Dates, "2023-01-01")
}

func TestWithShippingPoints_NewOrderShippingPointID_Cov(t *testing.T) {
	v := &WithShippingPoints{ShippingPoints: []*OrderShippingPoint{{ID: "SP1"}}}
	id := v.NewOrderShippingPointID()
	assert.NotEmpty(t, id)
}

func TestWithShippingPoints_DeleteShippingPoint_Cov(t *testing.T) {
	v := &WithShippingPoints{ShippingPoints: []*OrderShippingPoint{
		{ID: "SP1", Location: &ShippingPointLocation{ContactID: "loc1"}},
		{ID: "SP2", Location: &ShippingPointLocation{ContactID: "loc2"}},
	}}
	deletedID, remaining := v.DeleteShippingPoint("", "loc1")
	assert.Equal(t, "SP1", deletedID)
	assert.Len(t, remaining, 1)
	assert.Equal(t, "SP2", remaining[0].ID)
}

func TestOrderDbo_validateDtoCounterparties_Cov(t *testing.T) {
	order := &OrderDbo{
		OrderBase: OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer"},
		}}},
	}
	// Without keys it must fail.
	assert.Error(t, order.validateDtoCounterparties())
	// With keys set it passes.
	order.UpdateKeys()
	assert.NoError(t, order.validateDtoCounterparties())
}

func TestOrderDbo_validateDtoContacts_Cov(t *testing.T) {
	order := &OrderDbo{
		OrderBase: OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer"},
		}}},
		WithOrderContacts: WithOrderContacts{Contacts: []*OrderContact{validOrderContact("c1", "")}},
	}
	order.UpdateKeys()
	assert.NoError(t, order.validateDtoContacts())

	// orphaned contact (no matching counterparty)
	orphan := &OrderDbo{
		WithOrderContacts: WithOrderContacts{Contacts: []*OrderContact{validOrderContact("orphan", "")}},
	}
	assert.Error(t, orphan.validateDtoContacts())
}

func TestOrderDbo_validateDtoShippingPoints_Cov(t *testing.T) {
	order := &OrderDbo{
		OrderBase: OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "loc1", Role: CounterpartyRolePickPoint, CountryID: "US", Title: "Pick"},
		}}},
		WithShippingPoints: WithShippingPoints{ShippingPoints: []*OrderShippingPoint{
			{ID: "SP1",
				ShippingPointBase: ShippingPointBase{FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}}},
				Location:          &ShippingPointLocation{ContactID: "loc1"}},
		}},
	}
	assert.NoError(t, order.validateDtoShippingPoints())

	// shipping point pick task but missing counterparty
	bad := &OrderDbo{
		WithShippingPoints: WithShippingPoints{ShippingPoints: []*OrderShippingPoint{
			{ID: "SP1",
				ShippingPointBase: ShippingPointBase{FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}}},
				Location:          &ShippingPointLocation{ContactID: "missing"}},
		}},
	}
	assert.Error(t, bad.validateDtoShippingPoints())
}

func TestOrderDbo_validateDtoKeys_Cov(t *testing.T) {
	order := &OrderDbo{
		OrderBase: OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer"},
		}}},
		WithOrderContacts: WithOrderContacts{Contacts: []*OrderContact{validOrderContact("c1", "")}},
	}
	order.UpdateKeys()
	assert.NoError(t, order.validateDtoKeys())

	// key references a contact that is not present in contacts
	bad := &OrderDbo{}
	bad.Keys = []string{getContactKey("ghost")}
	assert.Error(t, bad.validateDtoKeys())
}
