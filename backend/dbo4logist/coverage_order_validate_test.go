package dbo4logist

import (
	"testing"
	"time"

	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/briefs4contactus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/stretchr/testify/assert"
)

// buildValidOrder builds a fully valid OrderDbo exercising most of OrderDbo.Validate.
func buildValidOrder() *OrderDbo {
	const spaceID = coretypes.SpaceID("space1")
	order := &OrderDbo{
		WithModified: dbmodels.NewWithModified(time.Now(), "u1"),
		WithSpaceID:  dbmodels.WithSpaceID{SpaceID: spaceID},
		WithSpaceIDs: dbmodels.WithSpaceIDs{SpaceIDs: []coretypes.SpaceID{spaceID}},
		WithUserIDs:  dbmodels.WithUserIDs{UserIDs: []string{"u1"}},
		OrderBase: OrderBase{
			Status:    OrderStatusDraft,
			Direction: OrderDirectionImport,
			Route: &OrderRoute{
				Origin:      TransitPoint{CountryID: "US"},
				Destination: TransitPoint{CountryID: "GB"},
			},
			WithCounterparties: WithCounterparties{Counterparties: []*OrderCounterparty{
				{ContactID: "buyer1", Role: CounterpartyRoleBuyer, CountryID: "US", Title: "Buyer"},
				{ContactID: "port1", Role: CounterpartyRolePortFrom, CountryID: "US", Title: "Port From"},
				{ContactID: "loc1", Role: CounterpartyRolePickPoint, CountryID: "US", Title: "Pick Location",
					Parent: &CounterpartyParent{ContactID: "buyer1", Role: CounterpartyRoleBuyer}},
			}},
		},
		WithOrderContacts: WithOrderContacts{Contacts: []*OrderContact{
			{ID: "buyer1", Type: briefs4contactus.ContactTypeCompany, Title: "Buyer", CountryID: "US"},
			{ID: "port1", Type: briefs4contactus.ContactTypeCompany, Title: "Port From", CountryID: "US"},
			{ID: "loc1", Type: briefs4contactus.ContactTypeLocation, Title: "Pick Location", CountryID: "US", ParentID: "buyer1"},
		}},
		WithOrderContainers: WithOrderContainers{Containers: []*OrderContainer{
			{ID: "C1", OrderContainerBase: OrderContainerBase{Type: ContainerType20ft}},
		}},
		WithShippingPoints: WithShippingPoints{ShippingPoints: []*OrderShippingPoint{
			{
				ID: "SP1",
				ShippingPointBase: ShippingPointBase{
					Status:       ShippingPointStatusPending,
					FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
				},
				Counterparty: ShippingPointCounterparty{ContactID: "port1", Title: "Port From"},
				Location:     &ShippingPointLocation{ContactID: "loc1", Title: "Pick Location", Address: &dbmodels.Address{CountryID: "US"}},
			},
		}},
		WithContainerPoints: WithContainerPoints{ContainerPoints: []*ContainerPoint{
			{
				ContainerID:     "C1",
				ShippingPointID: "SP1",
				ShippingPointBase: ShippingPointBase{
					Status:       ShippingPointStatusPending,
					FreightPoint: FreightPoint{Tasks: []ShippingPointTask{ShippingPointTaskPick}},
				},
			},
		}},
	}
	order.CountryIDs = []string{"US", "GB"}
	order.UpdateCalculatedFields()
	return order
}

func TestOrderDbo_Validate_HappyPath_Cov(t *testing.T) {
	order := buildValidOrder()
	if err := order.Validate(); err != nil {
		t.Fatalf("expected valid order, got error: %v", err)
	}
}

func TestOrderDbo_Validate_ErrorBranches_Cov(t *testing.T) {
	t.Run("missing_spaceID_in_spaceIDs", func(t *testing.T) {
		order := buildValidOrder()
		order.SpaceIDs = []coretypes.SpaceID{"other"}
		assert.Error(t, order.Validate())
	})
	t.Run("origin_country_missing_from_countryIDs", func(t *testing.T) {
		order := buildValidOrder()
		order.CountryIDs = []string{"GB"} // drop US (origin)
		assert.Error(t, order.Validate())
	})
	t.Run("bad_orderBase", func(t *testing.T) {
		order := buildValidOrder()
		order.Status = "bogus"
		assert.Error(t, order.Validate())
	})
	t.Run("counterparty_title_mismatch", func(t *testing.T) {
		order := buildValidOrder()
		order.Counterparties[0].Title = "Different Title"
		assert.Error(t, order.Validate())
	})
	t.Run("invalid_step", func(t *testing.T) {
		order := buildValidOrder()
		order.Steps = []*OrderStep{{ID: "s1", Status: "bogus"}}
		assert.Error(t, order.Validate())
	})
	t.Run("transit_country_missing", func(t *testing.T) {
		order := buildValidOrder()
		order.Route.TransitPoints = []*TransitPoint{{CountryID: "FR"}}
		assert.Error(t, order.Validate())
	})
}

func TestWithShippingPoints_validateOrder_Cov(t *testing.T) {
	order := *buildValidOrder()

	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, order.WithShippingPoints.validateOrder(order))
	})

	t.Run("invalid_self", func(t *testing.T) {
		bad := WithShippingPoints{ShippingPoints: []*OrderShippingPoint{{ID: ""}}}
		assert.Error(t, bad.validateOrder(order))
	})

	t.Run("location_contact_not_in_order", func(t *testing.T) {
		o := *buildValidOrder()
		o.ShippingPoints[0].Location = &ShippingPointLocation{
			ContactID: "ghost", Title: "Ghost",
			Address: &dbmodels.Address{CountryID: "US"},
		}
		assert.Error(t, o.WithShippingPoints.validateOrder(o))
	})
}
