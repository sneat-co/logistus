package dto4logist

import (
	"testing"

	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrderShippingPointRequest_Validate(t *testing.T) {
	valid := OrderShippingPointRequest{
		OrderRequest:    validOrderRequest(),
		ShippingPointID: "sp1",
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_order_request", func(t *testing.T) {
		v := valid
		v.OrderID = ""
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "OrderRequest")
	})
	t.Run("untrimmed_shipping_point_id", func(t *testing.T) {
		v := valid
		v.ShippingPointID = " sp1 "
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "shippingPointID")
	})
}

func TestAddContainerPoint_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		v := AddContainerPoint{ID: "c1", Tasks: []task{dbo4logist.ShippingPointTaskLoad}}
		assert.NoError(t, v.Validate())
	})
	t.Run("invalid_id", func(t *testing.T) {
		v := AddContainerPoint{ID: "", Tasks: []task{dbo4logist.ShippingPointTaskLoad}}
		assert.Error(t, v.Validate())
	})
	t.Run("missing_tasks", func(t *testing.T) {
		v := AddContainerPoint{ID: "c1"}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "tasks")
	})
}

func validAddOrderShippingPointRequest() AddOrderShippingPointRequest {
	return AddOrderShippingPointRequest{
		OrderRequest:      validOrderRequest(),
		Tasks:             []task{dbo4logist.ShippingPointTaskLoad},
		LocationContactID: "loc1",
	}
}

func TestAddOrderShippingPointRequest_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, validAddOrderShippingPointRequest().Validate())
	})
	t.Run("bad_order_request", func(t *testing.T) {
		v := validAddOrderShippingPointRequest()
		v.OrderID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("missing_tasks_without_containers", func(t *testing.T) {
		v := validAddOrderShippingPointRequest()
		v.Tasks = nil
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "tasks")
	})
	t.Run("missing_location_contact_id", func(t *testing.T) {
		v := validAddOrderShippingPointRequest()
		v.LocationContactID = ""
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "locationContactID")
	})
	t.Run("valid_with_containers", func(t *testing.T) {
		v := validAddOrderShippingPointRequest()
		v.Tasks = nil
		v.Containers = []AddContainerPoint{{ID: "c1", Tasks: []task{dbo4logist.ShippingPointTaskLoad}}}
		assert.NoError(t, v.Validate())
	})
	t.Run("invalid_container", func(t *testing.T) {
		v := validAddOrderShippingPointRequest()
		v.Containers = []AddContainerPoint{{ID: "", Tasks: []task{dbo4logist.ShippingPointTaskLoad}}}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "containers[0]")
	})
	t.Run("duplicate_container_ids", func(t *testing.T) {
		v := validAddOrderShippingPointRequest()
		v.Containers = []AddContainerPoint{
			{ID: "dup", Tasks: []task{dbo4logist.ShippingPointTaskLoad}},
			{ID: "dup", Tasks: []task{dbo4logist.ShippingPointTaskLoad}},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "duplicate")
	})
}

func validUpdateShippingPointRequest() UpdateShippingPointRequest {
	return UpdateShippingPointRequest{
		OrderShippingPointRequest: OrderShippingPointRequest{
			OrderRequest:    validOrderRequest(),
			ShippingPointID: "sp1",
		},
		SetFieldsRequest: SetFieldsRequest{
			SetStrings: map[string]string{"notes": "hello"},
		},
	}
}

func TestUpdateShippingPointRequest_Validate(t *testing.T) {
	t.Run("valid_set_strings", func(t *testing.T) {
		assert.NoError(t, validUpdateShippingPointRequest().Validate())
	})
	t.Run("valid_set_dates", func(t *testing.T) {
		v := validUpdateShippingPointRequest()
		v.SetStrings = nil
		v.SetDates = map[string]string{"scheduledStartDate": "2020-01-02"}
		assert.NoError(t, v.Validate())
	})
	t.Run("bad_shipping_point_request", func(t *testing.T) {
		v := validUpdateShippingPointRequest()
		v.OrderID = ""
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "OrderRequest")
	})
	t.Run("invalid_tasks", func(t *testing.T) {
		v := validUpdateShippingPointRequest()
		v.Tasks = []shippingPointTask{"bad-task"}
		assert.Error(t, v.Validate())
	})
	t.Run("invalid_set_fields_date", func(t *testing.T) {
		v := validUpdateShippingPointRequest()
		v.SetStrings = nil
		v.SetDates = map[string]string{"scheduledStartDate": "bad-date"}
		assert.Error(t, v.Validate())
	})
	t.Run("nothing_set", func(t *testing.T) {
		v := validUpdateShippingPointRequest()
		v.SetStrings = nil
		v.SetDates = nil
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "at least 1 must be set")
	})
	t.Run("unknown_date_field", func(t *testing.T) {
		v := validUpdateShippingPointRequest()
		v.SetStrings = nil
		v.SetDates = map[string]string{"unknownDate": "2020-01-02"}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "unknown field name")
	})
	t.Run("empty_date_field_name", func(t *testing.T) {
		v := validUpdateShippingPointRequest()
		v.SetStrings = nil
		v.SetDates = map[string]string{"": "2020-01-02"}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "field name must be set")
	})
	t.Run("empty_string_field_name", func(t *testing.T) {
		v := validUpdateShippingPointRequest()
		v.SetStrings = map[string]string{"": "value"}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "field name must be set")
	})
	t.Run("unknown_string_field", func(t *testing.T) {
		v := validUpdateShippingPointRequest()
		v.SetStrings = map[string]string{"unknownString": "value"}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "unknown field name")
	})
}
