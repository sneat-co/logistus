package dbo4logist

import (
	"testing"

	"github.com/dal-go/record/update"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/stretchr/testify/assert"
)

func TestFreightPoint_HasTask_Cov(t *testing.T) {
	v := FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick, ShippingPointTaskLoad}}
	assert.True(t, v.HasTask(ShippingPointTaskPick))
	assert.True(t, v.HasTask(ShippingPointTaskLoad))
	assert.False(t, v.HasTask(ShippingPointTaskUnload))
}

func TestFreightPoint_Validate_Cov(t *testing.T) {
	t.Run("valid_with_load", func(t *testing.T) {
		v := FreightPoint{
			Tasks:  []ShippingPointTask{ShippingPointTaskLoad},
			ToLoad: &FreightLoad{NumberOfPallets: 1},
		}
		assert.NoError(t, v.Validate())
	})
	t.Run("load_without_task", func(t *testing.T) {
		v := FreightPoint{
			Tasks:  []ShippingPointTask{ShippingPointTaskPick},
			ToLoad: &FreightLoad{NumberOfPallets: 1},
		}
		assert.Error(t, v.Validate())
	})
	t.Run("unload_without_task", func(t *testing.T) {
		v := FreightPoint{
			Tasks:    []ShippingPointTask{ShippingPointTaskPick},
			ToUnload: &FreightLoad{NumberOfPallets: 1},
		}
		assert.Error(t, v.Validate())
	})
	t.Run("bad_toLoad", func(t *testing.T) {
		v := FreightPoint{
			Tasks:  []ShippingPointTask{ShippingPointTaskLoad},
			ToLoad: &FreightLoad{NumberOfPallets: -1},
		}
		assert.Error(t, v.Validate())
	})
	t.Run("missing_tasks", func(t *testing.T) {
		v := FreightPoint{}
		assert.Error(t, v.Validate())
	})
}

func TestOrderBase_validateCounterparties_Cov(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		v := OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer"},
		}}}
		assert.NoError(t, v.validateCounterparties())
	})
	t.Run("parent_not_found", func(t *testing.T) {
		v := OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer",
				Parent: &CounterpartyParent{ContactID: "missing", Role: CounterpartyRoleDispatcher}},
		}}}
		assert.Error(t, v.validateCounterparties())
	})
	t.Run("parent_found", func(t *testing.T) {
		v := OrderBase{WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "p1", Role: CounterpartyRoleDispatcher, CountryID: "US", Title: "Dispatcher"},
			{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer",
				Parent: &CounterpartyParent{ContactID: "p1", Role: CounterpartyRoleDispatcher}},
		}}}
		assert.NoError(t, v.validateCounterparties())
	})
}

func TestOrderBrief_Validate_Cov(t *testing.T) {
	valid := OrderBrief{ID: "o1", OrderBase: OrderBase{Status: OrderStatusDraft, Direction: OrderDirectionImport}}
	assert.NoError(t, valid.Validate())

	assert.Error(t, OrderBrief{OrderBase: OrderBase{Status: OrderStatusDraft, Direction: OrderDirectionImport}}.Validate())
	assert.Error(t, OrderBrief{ID: "o1", OrderBase: OrderBase{Status: "bad", Direction: OrderDirectionImport}}.Validate())
}

func TestOrderBase_Validate_StatusBranches_Cov(t *testing.T) {
	// active order requires counterparties
	noCps := OrderBase{Status: OrderStatusActive, Direction: OrderDirectionImport}
	assert.Error(t, noCps.Validate())

	withCps := OrderBase{Status: OrderStatusActive, Direction: OrderDirectionImport,
		WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
			{ContactID: "c1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer"},
		}}}
	assert.NoError(t, withCps.Validate())

	// empty status & direction => 2 errors joined
	empties := OrderBase{}
	assert.Error(t, empties.Validate())

	// unknown direction
	badDir := OrderBase{Status: OrderStatusDraft, Direction: "sideways"}
	assert.Error(t, badDir.Validate())

	// bad route
	badRoute := OrderBase{Status: OrderStatusDraft, Direction: OrderDirectionImport,
		Route: &OrderRoute{Origin: TransitPoint{}, Destination: TransitPoint{CountryID: "GB"}}}
	assert.Error(t, badRoute.Validate())
}

func TestLogistCompanyRole_Helpers_Cov(t *testing.T) {
	assert.Equal(t, []string{"buyer", "trucker"},
		ConvertLogistSpaceRolesToStringSlice([]LogistSpaceRole{CompanyRoleBuyer, CompanyRoleTrucker}))

	assert.True(t, RolesChanged([]string{"buyer"}, []LogistSpaceRole{CompanyRoleTrucker}))
	assert.False(t, RolesChanged([]string{"buyer", "trucker"}, []LogistSpaceRole{CompanyRoleBuyer}))

	assert.True(t, IsKnownLogistCompanyRole(CompanyRoleBuyer))
	assert.False(t, IsKnownLogistCompanyRole(LogistSpaceRole("nonsense")))
}

func TestOrderCounter_Validate_Cov(t *testing.T) {
	assert.NoError(t, OrderCounter{Prefix: "P", LastNumber: 0}.Validate())
	assert.Error(t, OrderCounter{LastNumber: -1}.Validate())
}

func TestLogistSpaceDbo_Validate_Cov(t *testing.T) {
	valid := LogistSpaceDbo{
		WithUserIDs: dbmodels.WithUserIDs{UserIDs: []string{"u1"}},
		Roles:       []string{string(CompanyRoleBuyer)},
	}
	assert.NoError(t, valid.Validate())

	noRoles := LogistSpaceDbo{WithUserIDs: dbmodels.WithUserIDs{UserIDs: []string{"u1"}}}
	assert.Error(t, noRoles.Validate())

	badRole := LogistSpaceDbo{WithUserIDs: dbmodels.WithUserIDs{UserIDs: []string{"u1"}}, Roles: []string{"nope"}}
	assert.Error(t, badRole.Validate())

	untrimmedContact := LogistSpaceDbo{WithUserIDs: dbmodels.WithUserIDs{UserIDs: []string{"u1"}},
		Roles: []string{string(CompanyRoleBuyer)}, ContactID: " c1 "}
	assert.Error(t, untrimmedContact.Validate())

	longPrefix := LogistSpaceDbo{WithUserIDs: dbmodels.WithUserIDs{UserIDs: []string{"u1"}},
		Roles: []string{string(CompanyRoleBuyer)}, OrderNumberPrefix: "ABCDEF"}
	assert.Error(t, longPrefix.Validate())

	badCounter := LogistSpaceDbo{WithUserIDs: dbmodels.WithUserIDs{UserIDs: []string{"u1"}},
		Roles: []string{string(CompanyRoleBuyer)}, OrderCounters: map[string]OrderCounter{"x": {LastNumber: -1}}}
	assert.Error(t, badCounter.Validate())
}

func TestNewLogistSpaceEntry_Cov(t *testing.T) {
	entry := NewLogistSpaceEntry("space1")
	assert.NotNil(t, entry.Key)
	assert.NotNil(t, entry.Data)
	assert.NotNil(t, entry.Record)
	assert.NotEmpty(t, entry.ID)
}

func TestWithShippingPoints_Updates_Cov(t *testing.T) {
	empty := &WithShippingPoints{}
	updates := empty.Updates()
	assert.Len(t, updates, 1)
	assert.Equal(t, update.DeleteField, updates[0].Value())

	nonEmpty := &WithShippingPoints{ShippingPoints: []*OrderShippingPoint{{ID: "SP1"}}}
	updates = nonEmpty.Updates()
	assert.Len(t, updates, 1)
	assert.NotEqual(t, update.DeleteField, updates[0].Value())
}

func TestWithShippingPoints_Getters_Cov(t *testing.T) {
	sp := &OrderShippingPoint{ID: "SP1",
		Counterparty: ShippingPointCounterparty{ContactID: "cp1"},
		Location:     &ShippingPointLocation{ContactID: "loc1"}}
	v := &WithShippingPoints{ShippingPoints: []*OrderShippingPoint{sp}}

	i, got := v.GetShippingPointByID("SP1")
	assert.Equal(t, 0, i)
	assert.Same(t, sp, got)
	i, got = v.GetShippingPointByID("SPX")
	assert.Equal(t, -1, i)
	assert.Nil(t, got)

	i, got = v.GetShippingPointByContactID("cp1")
	assert.Equal(t, 0, i)
	assert.Same(t, sp, got)
	i, got = v.GetShippingPointByContactID("loc1")
	assert.Equal(t, 0, i)
	assert.Same(t, sp, got)
	i, got = v.GetShippingPointByContactID("nope")
	assert.Equal(t, -1, i)
	assert.Nil(t, got)
}

func TestWithShippingPoints_Validate_Cov(t *testing.T) {
	valid := &WithShippingPoints{ShippingPoints: []*OrderShippingPoint{
		{ID: "SP1",
			ShippingPointBase: ShippingPointBase{Status: ShippingPointStatusPending,
				FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}}},
			Counterparty: ShippingPointCounterparty{ContactID: "cp1", Title: "T"}},
	}}
	assert.NoError(t, valid.Validate())

	dupID := &WithShippingPoints{ShippingPoints: []*OrderShippingPoint{
		{ID: "SP1", ShippingPointBase: ShippingPointBase{Status: ShippingPointStatusPending,
			FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}}},
			Counterparty: ShippingPointCounterparty{ContactID: "cp1", Title: "T"}},
		{ID: "SP1", ShippingPointBase: ShippingPointBase{Status: ShippingPointStatusPending,
			FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}}},
			Counterparty: ShippingPointCounterparty{ContactID: "cp2", Title: "T"}},
	}}
	assert.Error(t, dupID.Validate())
}

func TestValidateShippingPointTasksRequest_Cov(t *testing.T) {
	assert.Error(t, ValidateShippingPointTasksRequest(nil, true))    // mustHave but empty
	assert.NoError(t, ValidateShippingPointTasksRequest(nil, false)) // empty allowed
	assert.NoError(t, ValidateShippingPointTasksRequest([]ShippingPointTask{ShippingPointTaskPick}, true))
	assert.Error(t, ValidateShippingPointTasksRequest([]ShippingPointTask{"bogus"}, false)) // invalid value
}

func TestOrderShippingPoint_Validate_LocationEqualsCounterparty_Cov(t *testing.T) {
	v := OrderShippingPoint{
		ID: "SP1",
		ShippingPointBase: ShippingPointBase{Status: ShippingPointStatusPending,
			FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}}},
		Counterparty: ShippingPointCounterparty{ContactID: "same", Title: "T"},
		Location: &ShippingPointLocation{ContactID: "same", Title: "L",
			Address: &dbmodels.Address{CountryID: "US"}},
	}
	assert.Error(t, v.Validate()) // location.contactID must differ from counterparty.contactID
}

func TestShippingPointLocation_Validate_Cov(t *testing.T) {
	assert.Error(t, ShippingPointLocation{Title: "T", Address: &dbmodels.Address{CountryID: "US"}}.Validate())      // missing contactID
	assert.Error(t, ShippingPointLocation{ContactID: "c1", Address: &dbmodels.Address{CountryID: "US"}}.Validate()) // missing title
	assert.Error(t, ShippingPointLocation{ContactID: "c1", Title: "T"}.Validate())                                  // missing address
	assert.NoError(t, ShippingPointLocation{ContactID: "c1", Title: "T", Address: &dbmodels.Address{CountryID: "US"}}.Validate())
}
