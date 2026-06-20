package dto4logist

import (
	"testing"

	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// validOrderRequest returns a fully valid OrderRequest used as a base for tests.
func validOrderRequest() OrderRequest {
	return OrderRequest{
		SpaceRequest: dto4spaceus.ValidSpaceRequest(),
		OrderID:      "order1",
	}
}

func TestDeleteSegmentsRequest_Validate_Branches(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		v := DeleteSegmentsRequest{OrderRequest: validOrderRequest()}
		assert.NoError(t, v.Validate())
	})
	t.Run("invalid_segments_filter", func(t *testing.T) {
		v := DeleteSegmentsRequest{OrderRequest: validOrderRequest()}
		v.FromShippingPointID = " sp1 "
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "fromShippingPointID")
	})
}

func TestCreateOrderRequest_Validate_Branches(t *testing.T) {
	t.Run("invalid_order", func(t *testing.T) {
		v := CreateOrderRequest{SpaceRequest: dto4spaceus.ValidSpaceRequest()}
		// Empty order has empty status & direction -> Order.Validate fails.
		err := v.Validate()
		require.Error(t, err)
	})
	t.Run("negative_number_of_containers", func(t *testing.T) {
		v := CreateOrderRequest{
			SpaceRequest: dto4spaceus.ValidSpaceRequest(),
			Order: dbo4logist.OrderBase{
				Direction: dbo4logist.OrderDirectionExport,
				Status:    dbo4logist.OrderStatusDraft,
			},
			NumberOfContainers: map[string]int{"c1": -1},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "numberOfContainers.c1")
	})
}

func TestNewOrderRequest(t *testing.T) {
	r := NewOrderRequest("space1", "order1")
	assert.Equal(t, "order1", r.OrderID)
	assert.NoError(t, r.Validate())
}

func TestValidateID(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		assert.Error(t, validateID("id", ""))
	})
	t.Run("whitespace_only", func(t *testing.T) {
		assert.Error(t, validateID("id", "   "))
	})
	t.Run("contains_space", func(t *testing.T) {
		err := validateID("id", "a b")
		require.Error(t, err)
		assert.ErrorContains(t, err, "must not contain spaces")
	})
	t.Run("contains_tab", func(t *testing.T) {
		assert.Error(t, validateID("id", "a\tb"))
	})
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, validateID("id", "abc"))
	})
}

func TestValidateContainerID(t *testing.T) {
	assert.NoError(t, validateContainerID("containerID", "c1"))
	assert.Error(t, validateContainerID("containerID", ""))
}

func TestDeleteOrderCounterpartyRequest_Validate(t *testing.T) {
	valid := DeleteOrderCounterpartyRequest{
		OrderRequest: validOrderRequest(),
		Role:         dbo4logist.CounterpartyRoleBuyer,
		ContactID:    "contact1",
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_order_request", func(t *testing.T) {
		v := valid
		v.OrderID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("missing_role", func(t *testing.T) {
		v := valid
		v.Role = ""
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "role")
	})
	t.Run("missing_contact_id", func(t *testing.T) {
		v := valid
		v.ContactID = ""
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "contactID")
	})
}

func TestSetOrderStatusRequest_Validate(t *testing.T) {
	valid := SetOrderStatusRequest{
		OrderRequest: validOrderRequest(),
		Status:       dbo4logist.OrderStatusActive,
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_space_request", func(t *testing.T) {
		v := valid
		v.SpaceID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("missing_status", func(t *testing.T) {
		v := valid
		v.Status = ""
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "status")
	})
}

func TestSetOrderCounterparty_Validate(t *testing.T) {
	valid := SetOrderCounterparty{ContactID: "c1", Role: "buyer", RefNumber: "ref"}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("missing_contact_id", func(t *testing.T) {
		v := valid
		v.ContactID = ""
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "contactID")
	})
	t.Run("missing_role", func(t *testing.T) {
		v := valid
		v.Role = ""
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "role")
	})
}

func TestSetOrderCounterpartiesRequest_Validate(t *testing.T) {
	valid := SetOrderCounterpartiesRequest{
		OrderRequest:   validOrderRequest(),
		Counterparties: []SetOrderCounterparty{{ContactID: "c1", Role: "buyer"}},
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_order_request", func(t *testing.T) {
		v := valid
		v.OrderID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("empty_counterparties", func(t *testing.T) {
		v := valid
		v.Counterparties = nil
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "counterparties")
	})
	t.Run("invalid_counterparty", func(t *testing.T) {
		v := SetOrderCounterpartiesRequest{
			OrderRequest:   validOrderRequest(),
			Counterparties: []SetOrderCounterparty{{ContactID: "", Role: "buyer"}},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "counterparties[0]")
	})
}

func TestOrderResponse_Validate(t *testing.T) {
	t.Run("missing_order", func(t *testing.T) {
		err := OrderResponse{}.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "order")
	})
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, OrderResponse{OrderDto: &dbo4logist.OrderDbo{}}.Validate())
	})
}

func TestSetFieldsRequest_Validate(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		assert.NoError(t, SetFieldsRequest{}.Validate())
	})
	t.Run("valid_dates_and_strings", func(t *testing.T) {
		v := SetFieldsRequest{
			SetDates:   map[string]string{"d": "2020-01-02"},
			SetStrings: map[string]string{"s": "value"},
		}
		assert.NoError(t, v.Validate())
	})
	t.Run("invalid_date", func(t *testing.T) {
		v := SetFieldsRequest{SetDates: map[string]string{"d": "not-a-date"}}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "setDates.d")
	})
	t.Run("untrimmed_string", func(t *testing.T) {
		v := SetFieldsRequest{SetStrings: map[string]string{"s": " spaced "}}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "setStrings.s")
	})
}

func TestSetLogistSpaceSettingsRequest_Validate(t *testing.T) {
	valid := SetLogistSpaceSettingsRequest{
		SpaceRequest: dto4spaceus.ValidSpaceRequest(),
		Roles:        []dbo4logist.LogistSpaceRole{dbo4logist.CompanyRoleBuyer},
		Address:      dbmodels.Address{CountryID: "IE"},
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_space_request", func(t *testing.T) {
		v := valid
		v.SpaceID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("no_roles", func(t *testing.T) {
		v := valid
		v.Roles = nil
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "roles")
	})
	t.Run("unknown_role", func(t *testing.T) {
		v := valid
		v.Roles = []dbo4logist.LogistSpaceRole{"not-a-role"}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "roles[0]")
	})
	t.Run("invalid_address", func(t *testing.T) {
		v := valid
		v.Address = dbmodels.Address{CountryID: ""}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "countryID")
	})
	t.Run("untrimmed_vat_number", func(t *testing.T) {
		v := valid
		v.VATNumber = " vat "
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "should be trimmed")
	})
	t.Run("too_long_vat_number", func(t *testing.T) {
		v := valid
		v.VATNumber = "123456789012345678901"
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "vatNumber")
	})
	t.Run("untrimmed_order_number_prefix", func(t *testing.T) {
		v := valid
		v.OrderNumberPrefix = " p "
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "orderNumberPrefix")
	})
	t.Run("too_long_order_number_prefix", func(t *testing.T) {
		v := valid
		v.OrderNumberPrefix = "ABCDEF"
		assert.Error(t, v.Validate())
	})
}
