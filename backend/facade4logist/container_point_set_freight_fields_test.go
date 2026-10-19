package facade4logist

import (
	"testing"

	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/logistus/backend/mocks4logist"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/stretchr/testify/assert"
)

func Test_txSetContainerPointFreightFields(t *testing.T) {
	type args struct {
		params  *OrderWorkerParams
		request dto4logist.SetContainerPointFreightFieldsRequest
	}
	setArgs := func(containerID, shippingPointID, task, name string, value int) args {
		return args{
			request: dto4logist.SetContainerPointFreightFieldsRequest{
				ContainerPointRequest: dto4logist.ContainerPointRequest{
					ContainerID:     containerID,
					ShippingPointID: shippingPointID,
					OrderRequest:    dto4logist.NewOrderRequest("space1", "order1"),
				},
				Task: task,
				Integers: map[string]*int{
					name: &value,
				},
			},
			params: &OrderWorkerParams{
				Order: dbo4logist.Order{
					Dto: mocks4logist.ValidOrderDto1(t),
				},
			},
		}
	}
	preAssert := func(t *testing.T, args args) {
		containerPoint := args.params.Order.Dto.GetContainerPoint(args.request.ContainerID, args.request.ShippingPointID)
		if !assert.NotNil(t, containerPoint, "container point not found") {
			panic("container point not found")
		}
		if !assert.Equal(t, 1, len(containerPoint.Tasks)) {
			panic("unexpected container point tasks")
		}
		if !assert.Equal(t, dbo4logist.ShippingPointTaskLoad, containerPoint.Tasks[0]) {
			panic("unexpected container point task")
		}
	}
	postAssertContainerPoint := func(t *testing.T, args args, err error) (*dbo4logist.ContainerPoint, bool) {
		assert.Nil(t, err)
		assert.True(t, args.params.Changed.ContainerPoints)
		containerPoint := args.params.Order.Dto.GetContainerPoint(args.request.ContainerID, args.request.ShippingPointID)
		if !assert.NotNil(t, containerPoint, "container point not found") {
			return containerPoint, false
		}
		assert.Equal(t, 1, len(containerPoint.Tasks))
		assert.Equal(t, args.request.Task, containerPoint.Tasks[0])
		return containerPoint, true
	}
	tests := []struct {
		name       string
		args       args
		preAssert  func(t *testing.T, args args)
		postAssert func(t *testing.T, args args, err error)
	}{
		{
			name: "set_load_pallets",
			args: setArgs(mocks4logist.Container1ID, mocks4logist.ShippingPoint2With2ContainersID, dbo4logist.ShippingPointTaskLoad, "numberOfPallets", 3),
			preAssert: func(t *testing.T, args args) {
				preAssert(t, args)
			},
			postAssert: func(t *testing.T, args args, err error) {
				containerPoint, ok := postAssertContainerPoint(t, args, err)
				if !ok {
					return
				}
				assert.Equal(t, *args.request.Integers["numberOfPallets"], containerPoint.ToLoad.NumberOfPallets)
			},
		},
		{
			name: "set_load_weight",
			args: setArgs(mocks4logist.Container1ID, mocks4logist.ShippingPoint2With2ContainersID, dbo4logist.ShippingPointTaskLoad, "grossWeightKg", 132),
			preAssert: func(t *testing.T, args args) {
				preAssert(t, args)
			},
			postAssert: func(t *testing.T, args args, err error) {
				containerPoint, ok := postAssertContainerPoint(t, args, err)
				if !ok {
					return
				}
				assert.Equal(t, *args.request.Integers["grossWeightKg"], containerPoint.ToLoad.GrossWeightKg)
			},
		},
		{
			name: "set_load_volume",
			args: setArgs(mocks4logist.Container1ID, mocks4logist.ShippingPoint2With2ContainersID, dbo4logist.ShippingPointTaskLoad, "volumeM3", 4),
			preAssert: func(t *testing.T, args args) {
				preAssert(t, args)
			},
			postAssert: func(t *testing.T, args args, err error) {
				containerPoint, ok := postAssertContainerPoint(t, args, err)
				if !ok {
					return
				}
				assert.Equal(t, *args.request.Integers["volumeM3"], containerPoint.ToLoad.VolumeM3)
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.preAssert(t, tt.args)
			err := txSetContainerPointFreightFields(tt.args.params, tt.args.request)
			tt.postAssert(t, tt.args, err)
		})
	}

	t.Run("nil_integers_and_unload_task", func(t *testing.T) {
		params := &OrderWorkerParams{
			Order: dbo4logist.Order{
				Dto: mocks4logist.ValidOrderDto1(t),
			},
		}
		req := dto4logist.SetContainerPointFreightFieldsRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{
				ContainerID:     mocks4logist.Container1ID,
				ShippingPointID: mocks4logist.ShippingPoint2With2ContainersID,
			},
			Task: dbo4logist.ShippingPointTaskUnload,
			Integers: map[string]*int{
				"numberOfPallets": nil,
				"grossWeightKg":   nil,
				"volumeM3":        nil,
			},
		}
		err := txSetContainerPointFreightFields(params, req)
		assert.NoError(t, err)
		cp := params.Order.Dto.GetContainerPoint(mocks4logist.Container1ID, mocks4logist.ShippingPoint2With2ContainersID)
		assert.NotNil(t, cp.ToUnload)
		assert.Equal(t, 0, cp.ToUnload.NumberOfPallets)
		assert.Equal(t, 0, cp.ToUnload.GrossWeightKg)
		assert.Equal(t, 0, cp.ToUnload.VolumeM3)
	})

	t.Run("unknown_field_error", func(t *testing.T) {
		val := 10
		params := &OrderWorkerParams{
			Order: dbo4logist.Order{
				Dto: mocks4logist.ValidOrderDto1(t),
			},
		}
		req := dto4logist.SetContainerPointFreightFieldsRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{
				ContainerID:     mocks4logist.Container1ID,
				ShippingPointID: mocks4logist.ShippingPoint2With2ContainersID,
			},
			Task: dbo4logist.ShippingPointTaskLoad,
			Integers: map[string]*int{
				"unknownField": &val,
			},
		}
		err := txSetContainerPointFreightFields(params, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unknown freight load name")
	})

	t.Run("point_not_found", func(t *testing.T) {
		params := &OrderWorkerParams{
			Order: dbo4logist.Order{
				Dto: mocks4logist.ValidOrderDto1(t),
			},
		}
		req := dto4logist.SetContainerPointFreightFieldsRequest{
			ContainerPointRequest: dto4logist.ContainerPointRequest{
				ContainerID:     "missing",
				ShippingPointID: "missing",
			},
		}
		err := txSetContainerPointFreightFields(params, req)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "container point not found")
	})
}

func TestSetContainerPointFreightFields(t *testing.T) {
	origRunOrderWorker := RunOrderWorker
	defer func() { RunOrderWorker = origRunOrderWorker }()

	RunOrderWorker = func(ctx facade.ContextWithUser, request dto4logist.OrderRequest, worker orderWorker) (err error) {
		return worker(ctx, nil, &OrderWorkerParams{Order: dbo4logist.Order{Dto: &dbo4logist.OrderDbo{}}})
	}

	request := dto4logist.SetContainerPointFreightFieldsRequest{
		ContainerPointRequest: dto4logist.ContainerPointRequest{
			OrderRequest:    dto4logist.NewOrderRequest("space1", "order1"),
			ContainerID:     "c1",
			ShippingPointID: "sp1",
		},
	}
	err := SetContainerPointFreightFields(nil, request)
	assert.NotNil(t, err)
}
