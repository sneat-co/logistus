package dto4logist

import (
	"testing"

	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPointOfNewContainer_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		v := PointOfNewContainer{ShippingPointID: "sp1"}
		assert.NoError(t, v.Validate())
	})
	t.Run("missing_shipping_point_id", func(t *testing.T) {
		v := PointOfNewContainer{}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "shippingPointID")
	})
}

func validNewContainer() NewContainer {
	return NewContainer{
		OrderContainerBase: dbo4logist.OrderContainerBase{Type: "unknown"},
		Points:             []PointOfNewContainer{{ShippingPointID: "sp1"}},
	}
}

func TestNewContainer_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, validNewContainer().Validate())
	})
	t.Run("invalid_container_base", func(t *testing.T) {
		v := validNewContainer()
		v.Type = "" // missing type
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "type")
	})
	t.Run("invalid_point", func(t *testing.T) {
		v := validNewContainer()
		v.Points = []PointOfNewContainer{{ShippingPointID: ""}}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "points[0]")
	})
}

func validAddContainersRequest() AddContainersRequest {
	return AddContainersRequest{
		OrderRequest: validOrderRequest(),
		Containers:   []NewContainer{validNewContainer()},
	}
}

func TestAddContainersRequest_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, validAddContainersRequest().Validate())
	})
	t.Run("bad_order_request", func(t *testing.T) {
		v := validAddContainersRequest()
		v.OrderID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("no_containers", func(t *testing.T) {
		v := validAddContainersRequest()
		v.Containers = nil
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "containers")
	})
	t.Run("invalid_container", func(t *testing.T) {
		v := validAddContainersRequest()
		bad := validNewContainer()
		bad.Type = ""
		v.Containers = []NewContainer{bad}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "containers[0]")
	})
}

func validContainerRequest() ContainerRequest {
	return ContainerRequest{OrderRequest: validOrderRequest(), ContainerID: "c1"}
}

func TestContainerRequest_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, validContainerRequest().Validate())
	})
	t.Run("bad_order_request", func(t *testing.T) {
		v := validContainerRequest()
		v.OrderID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("invalid_container_id", func(t *testing.T) {
		v := validContainerRequest()
		v.ContainerID = ""
		assert.Error(t, v.Validate())
	})
}

func TestSetContainerFieldsRequest_Validate(t *testing.T) {
	valid := SetContainerFieldsRequest{
		ContainerRequest: validContainerRequest(),
		SetFieldsRequest: SetFieldsRequest{SetStrings: map[string]string{"number": "ABC"}},
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_container_request", func(t *testing.T) {
		v := valid
		v.ContainerID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("invalid_set_fields", func(t *testing.T) {
		v := SetContainerFieldsRequest{
			ContainerRequest: validContainerRequest(),
			SetFieldsRequest: SetFieldsRequest{SetStrings: map[string]string{"number": " spaced "}},
		}
		assert.Error(t, v.Validate())
	})
	t.Run("unknown_string_field", func(t *testing.T) {
		v := SetContainerFieldsRequest{
			ContainerRequest: validContainerRequest(),
			SetFieldsRequest: SetFieldsRequest{SetStrings: map[string]string{"unknown": "x"}},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "unknown field name")
	})
	t.Run("empty_string_field_name", func(t *testing.T) {
		v := SetContainerFieldsRequest{
			ContainerRequest: validContainerRequest(),
			SetFieldsRequest: SetFieldsRequest{SetStrings: map[string]string{"": "x"}},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "setStrings")
	})
	t.Run("set_dates_not_allowed", func(t *testing.T) {
		v := SetContainerFieldsRequest{
			ContainerRequest: validContainerRequest(),
			SetFieldsRequest: SetFieldsRequest{SetDates: map[string]string{"d": "2020-01-02"}},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "unknown field name")
	})
}
