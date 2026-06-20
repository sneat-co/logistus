package dto4logist

import (
	"testing"

	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validContainerPointRequest() ContainerPointRequest {
	return ContainerPointRequest{
		OrderRequest:    validOrderRequest(),
		ShippingPointID: "sp1",
		ContainerID:     "c1",
	}
}

func TestContainerPointsRequest_Validate(t *testing.T) {
	valid := ContainerPointsRequest{
		OrderRequest:     validOrderRequest(),
		ContainerID:      "c1",
		ShippingPointIDs: []string{"sp1"},
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_order_request", func(t *testing.T) {
		v := valid
		v.OrderID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("invalid_container_id", func(t *testing.T) {
		v := valid
		v.ContainerID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("no_shipping_point_ids", func(t *testing.T) {
		v := valid
		v.ShippingPointIDs = nil
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "shippingPointIDs")
	})
	t.Run("invalid_shipping_point_id", func(t *testing.T) {
		v := valid
		v.ShippingPointIDs = []string{" sp1 "}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "shippingPointIDs[0]")
	})
}

func TestContainerPointRequest_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, validContainerPointRequest().Validate())
	})
	t.Run("bad_order_request", func(t *testing.T) {
		v := validContainerPointRequest()
		v.OrderID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("invalid_container_id", func(t *testing.T) {
		v := validContainerPointRequest()
		v.ContainerID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("invalid_shipping_point_id", func(t *testing.T) {
		v := validContainerPointRequest()
		v.ShippingPointID = " sp1 "
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "shippingPointID")
	})
}

func validContainerPoint() dbo4logist.ContainerPoint {
	cp := dbo4logist.ContainerPoint{
		ContainerID:     "c1",
		ShippingPointID: "sp1",
	}
	cp.Status = dbo4logist.ShippingPointStatusPending
	cp.Tasks = []dbo4logist.ShippingPointTask{dbo4logist.ShippingPointTaskLoad}
	return cp
}

func TestAddContainerPointsRequest_Validate(t *testing.T) {
	valid := AddContainerPointsRequest{
		OrderRequest:    validOrderRequest(),
		ContainerPoints: []dbo4logist.ContainerPoint{validContainerPoint()},
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_order_request", func(t *testing.T) {
		v := valid
		v.OrderID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("invalid_container_point", func(t *testing.T) {
		v := AddContainerPointsRequest{
			OrderRequest:    validOrderRequest(),
			ContainerPoints: []dbo4logist.ContainerPoint{{}},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "containerPoints[0]")
	})
}

func TestUpdateContainerPointRequest_Validate(t *testing.T) {
	valid := UpdateContainerPointRequest{
		ContainerPointRequest: validContainerPointRequest(),
	}
	valid.Tasks = []dbo4logist.ShippingPointTask{dbo4logist.ShippingPointTaskLoad}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_order_request", func(t *testing.T) {
		v := valid
		v.OrderID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("invalid_shipping_point_id", func(t *testing.T) {
		v := valid
		v.ShippingPointID = " sp1 "
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "shippingPointID")
	})
	t.Run("invalid_container_id", func(t *testing.T) {
		v := valid
		v.ContainerID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("invalid_freight_point", func(t *testing.T) {
		v := UpdateContainerPointRequest{ContainerPointRequest: validContainerPointRequest()}
		v.ToLoad = &dbo4logist.FreightLoad{NumberOfPallets: -1}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "FreightPoint")
	})
}

func TestSetContainerPointTaskRequest_Validate(t *testing.T) {
	valid := SetContainerPointTaskRequest{
		ContainerPointRequest: validContainerPointRequest(),
		Task:                  dbo4logist.ShippingPointTaskLoad,
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_container_point_request", func(t *testing.T) {
		v := valid
		v.ContainerID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("invalid_task", func(t *testing.T) {
		v := valid
		v.Task = "bad-task"
		assert.Error(t, v.Validate())
	})
}

func TestSetContainerEndpointFieldsRequest_Validate(t *testing.T) {
	contactID := "by1"
	valid := SetContainerEndpointFieldsRequest{
		ContainerPointRequest: validContainerPointRequest(),
		Side:                  dbo4logist.EndpointSideArrival,
		ByContactID:           &contactID,
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_container_point_request", func(t *testing.T) {
		v := valid
		v.ContainerID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("missing_side", func(t *testing.T) {
		v := valid
		v.Side = ""
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "side")
	})
	t.Run("invalid_side", func(t *testing.T) {
		v := valid
		v.Side = "middle"
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "side")
	})
	t.Run("nothing_set", func(t *testing.T) {
		v := SetContainerEndpointFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			Side:                  dbo4logist.EndpointSideArrival,
		}
		assert.Error(t, v.Validate())
	})
	t.Run("valid_dates_and_times", func(t *testing.T) {
		v := SetContainerEndpointFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			Side:                  dbo4logist.EndpointSideDeparture,
			Dates:                 map[string]string{"scheduled": "2020-01-02"},
			Times:                 map[string]string{"scheduled": "12:30"},
		}
		assert.NoError(t, v.Validate())
	})
	t.Run("empty_date_name", func(t *testing.T) {
		v := SetContainerEndpointFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			Side:                  dbo4logist.EndpointSideArrival,
			Dates:                 map[string]string{"": "2020-01-02"},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "dates")
	})
	t.Run("invalid_date_value", func(t *testing.T) {
		v := SetContainerEndpointFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			Side:                  dbo4logist.EndpointSideArrival,
			Dates:                 map[string]string{"scheduled": "bad-date"},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "dates.scheduled")
	})
	t.Run("empty_time_name", func(t *testing.T) {
		v := SetContainerEndpointFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			Side:                  dbo4logist.EndpointSideArrival,
			Times:                 map[string]string{"": "12:30"},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "times")
	})
	t.Run("invalid_time_value", func(t *testing.T) {
		v := SetContainerEndpointFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			Side:                  dbo4logist.EndpointSideArrival,
			Times:                 map[string]string{"scheduled": "99:99"},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "times.scheduled")
	})
}

func TestSetContainerPointFieldsRequest_Validate(t *testing.T) {
	valid := SetContainerPointFieldsRequest{
		ContainerPointRequest: validContainerPointRequest(),
		SetStrings:            map[string]string{"notes": "hello"},
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_container_point_request", func(t *testing.T) {
		v := valid
		v.ContainerID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("notes_too_long", func(t *testing.T) {
		v := SetContainerPointFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			SetStrings:            map[string]string{"notes": string(make([]byte, 10001))},
		}
		assert.Error(t, v.Validate())
	})
	t.Run("valid_ref_number", func(t *testing.T) {
		v := SetContainerPointFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			SetStrings:            map[string]string{"refNumber": "ref1"},
		}
		assert.NoError(t, v.Validate())
	})
	t.Run("ref_number_too_long", func(t *testing.T) {
		v := SetContainerPointFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			SetStrings:            map[string]string{"refNumber": string(make([]byte, 51))},
		}
		assert.Error(t, v.Validate())
	})
	t.Run("empty_field_name", func(t *testing.T) {
		v := SetContainerPointFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			SetStrings:            map[string]string{"": "x"},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "must not be empty")
	})
	t.Run("unknown_field_name", func(t *testing.T) {
		v := SetContainerPointFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			SetStrings:            map[string]string{"unknown": "x"},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "unknown field name")
	})
}

func TestSetContainerPointFreightFieldsRequest_Validate(t *testing.T) {
	n := 5
	valid := SetContainerPointFreightFieldsRequest{
		ContainerPointRequest: validContainerPointRequest(),
		Task:                  dbo4logist.ShippingPointTaskLoad,
		Integers:              map[string]*int{"pallets": &n},
	}
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, valid.Validate())
	})
	t.Run("bad_container_point_request", func(t *testing.T) {
		v := valid
		v.ContainerID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("negative_integer", func(t *testing.T) {
		neg := -1
		v := SetContainerPointFreightFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			Task:                  dbo4logist.ShippingPointTaskLoad,
			Integers:              map[string]*int{"pallets": &neg},
		}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "integers.pallets")
	})
	t.Run("invalid_task", func(t *testing.T) {
		v := SetContainerPointFreightFieldsRequest{
			ContainerPointRequest: validContainerPointRequest(),
			Task:                  "bad-task",
		}
		assert.Error(t, v.Validate())
	})
}
