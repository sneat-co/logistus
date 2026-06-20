package dbo4logist

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func buildCounterparties() WithCounterparties {
	return WithCounterparties{Counterparties: []*OrderCounterparty{
		{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer"},
		{ContactID: "c2", Role: CounterpartyRoleTrucker, CountryID: "US", Title: "Trucker"},
		{ContactID: "c1", Role: CounterpartyRoleTrucker, CountryID: "US", Title: "Buyer-as-Trucker"},
	}}
}

func TestWithCounterparties_GetCounterpartyByRole_Cov(t *testing.T) {
	v := buildCounterparties()
	i, cp := v.GetCounterpartyByRole(CounterpartyRoleBuyer)
	assert.Equal(t, 0, i)
	assert.Equal(t, "c1", cp.ContactID)

	i, cp = v.GetCounterpartyByRole(CounterpartyRoleReceiver)
	assert.Equal(t, -1, i)
	assert.Nil(t, cp)
}

func TestWithCounterparties_GetCounterpartiesByRole_Cov(t *testing.T) {
	v := buildCounterparties()
	truckers := v.GetCounterpartiesByRole(CounterpartyRoleTrucker)
	assert.Len(t, truckers, 2)
	assert.Empty(t, v.GetCounterpartiesByRole(CounterpartyRoleReceiver))
}

func TestWithCounterparties_GetCounterpartiesByContactID_Cov(t *testing.T) {
	v := buildCounterparties()
	byC1 := v.GetCounterpartiesByContactID("c1")
	assert.Len(t, byC1, 2)
	assert.Empty(t, v.GetCounterpartiesByContactID("cX"))
}

func TestWithCounterparties_GetCounterpartyByRoleAndContactID_Cov(t *testing.T) {
	v := buildCounterparties()
	i, cp := v.GetCounterpartyByRoleAndContactID(CounterpartyRoleTrucker, "c1")
	assert.Equal(t, 2, i)
	assert.Equal(t, "Buyer-as-Trucker", cp.Title)

	i, cp = v.GetCounterpartyByRoleAndContactID(CounterpartyRoleBuyer, "cX")
	assert.Equal(t, -1, i)
	assert.Nil(t, cp)
}

func TestWithCounterparties_GetCounterpartyByContactID_Cov(t *testing.T) {
	v := buildCounterparties()
	i, cp := v.GetCounterpartyByContactID("c2")
	assert.Equal(t, 1, i)
	assert.Equal(t, CounterpartyRoleTrucker, cp.Role)

	i, cp = v.GetCounterpartyByContactID("cX")
	assert.Equal(t, -1, i)
	assert.Nil(t, cp)
}

func TestWithCounterparties_Updates_Cov(t *testing.T) {
	v := buildCounterparties()
	updates := v.Updates()
	assert.Len(t, updates, 1)
}
