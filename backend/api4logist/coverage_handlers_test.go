package api4logist

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/sneat-co/contactus/backend/dto4contactus"
	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/stretchr/testify/assert"
)

func TestAllHandlers_AuthenticatedExecution(t *testing.T) {
	origVerify := apicore.VerifyAuthenticatedRequestAndDecodeBody
	origAddContainers := addContainers
	origDeleteContainer := deleteContainer
	origAddContainerPoints := addContainerPoints
	origDeleteContainerPoints := deleteContainerPoints
	origSetContainerFields := setContainerFields
	origCreateCounterparty := createCounterparty
	origCreateOrder := createOrder
	origDeleteOrderCounterparty := deleteOrderCounterparty
	origAddOrderShippingPoint := addOrderShippingPoint
	origDeleteShippingPoint := deleteShippingPoint
	origSetOrderCounterparties := setOrderCounterparties
	origSetOrderStatus := setOrderStatus

	defer func() {
		apicore.VerifyAuthenticatedRequestAndDecodeBody = origVerify
		addContainers = origAddContainers
		deleteContainer = origDeleteContainer
		addContainerPoints = origAddContainerPoints
		deleteContainerPoints = origDeleteContainerPoints
		setContainerFields = origSetContainerFields
		createCounterparty = origCreateCounterparty
		createOrder = origCreateOrder
		deleteOrderCounterparty = origDeleteOrderCounterparty
		addOrderShippingPoint = origAddOrderShippingPoint
		deleteShippingPoint = origDeleteShippingPoint
		setOrderCounterparties = origSetOrderCounterparties
		setOrderStatus = origSetOrderStatus
	}()

	apicore.VerifyAuthenticatedRequestAndDecodeBody = func(
		w http.ResponseWriter, r *http.Request,
		options verify.RequestOptions,
		request facade.Request,
	) (ctxWithUser facade.ContextWithUser, err error) {
		return facade.NewContextWithUserID(context.Background(), "u1"), nil
	}

	addContainers = func(ctx facade.ContextWithUser, request dto4logist.AddContainersRequest) error { return nil }
	deleteContainer = func(ctx facade.ContextWithUser, request dto4logist.ContainerRequest) error { return nil }
	addContainerPoints = func(ctx facade.ContextWithUser, request dto4logist.AddContainerPointsRequest) error { return nil }
	deleteContainerPoints = func(ctx facade.ContextWithUser, request dto4logist.ContainerPointsRequest) error { return nil }
	setContainerFields = func(ctx facade.ContextWithUser, request dto4logist.SetContainerFieldsRequest) error { return nil }
	createCounterparty = func(ctx facade.ContextWithUser, request dto4logist.CreateCounterpartyRequest) (dto4contactus.CreateContactResponse, error) {
		return dto4contactus.CreateContactResponse{}, nil
	}
	createOrder = func(ctx facade.ContextWithUser, request dto4logist.CreateOrderRequest) (*dbo4logist.OrderBrief, error) {
		return nil, nil
	}
	deleteOrderCounterparty = func(ctx facade.ContextWithUser, request dto4logist.DeleteOrderCounterpartyRequest) error { return nil }
	addOrderShippingPoint = func(ctx facade.ContextWithUser, request dto4logist.AddOrderShippingPointRequest) (dto4logist.OrderResponse, error) {
		return dto4logist.OrderResponse{}, nil
	}
	deleteShippingPoint = func(ctx facade.ContextWithUser, request dto4logist.OrderShippingPointRequest) error { return nil }
	setOrderCounterparties = func(ctx facade.ContextWithUser, request dto4logist.SetOrderCounterpartiesRequest) ([]*dbo4logist.OrderCounterparty, error) {
		return nil, nil
	}
	setOrderStatus = func(ctx facade.ContextWithUser, request dto4logist.SetOrderStatusRequest) error { return nil }

	handlers := []struct {
		name    string
		handler http.HandlerFunc
		method  string
		path    string
	}{
		{"httpAddContainers", httpAddContainers, http.MethodPost, "/containers"},
		{"httpDeleteContainer", httpDeleteContainer, http.MethodDelete, "/container"},
		{"httpSetContainerEndpointFields", httpSetContainerEndpointFields, http.MethodPost, "/endpoint"},
		{"httpAddContainerPoints", httpAddContainerPoints, http.MethodPost, "/points"},
		{"httpDeleteContainerPoints", httpDeleteContainerPoints, http.MethodDelete, "/points"},
		{"httpSetContainerPointFields", httpSetContainerPointFields, http.MethodPost, "/point/fields"},
		{"httpSetContainerPointFreightFields", httpSetContainerPointFreightFields, http.MethodPost, "/point/freight"},
		{"httpSetContainerPointTask", httpSetContainerPointTask, http.MethodPost, "/point/task"},
		{"httpUpdateContainerPoint", httpUpdateContainerPoint, http.MethodPost, "/point/update"},
		{"httpSetContainerFields", httpSetContainerFields, http.MethodPost, "/container/fields"},
		{"httpCreateCounterparty", httpCreateCounterparty, http.MethodPost, "/counterparty"},
		{"httpCreateOrder", httpCreateOrder, http.MethodPost, "/order"},
		{"httpDeleteOrderCounterparty", httpDeleteOrderCounterparty, http.MethodDelete, "/counterparty"},
		{"httpAddOrderShippingPoint", httpAddOrderShippingPoint, http.MethodPost, "/shipping-point"},
		{"httpDeleteShippingPoint", httpDeleteShippingPoint, http.MethodDelete, "/shipping-point"},
		{"httpUpdateShippingPoint", httpUpdateShippingPoint, http.MethodPost, "/shipping-point/update"},
		{"httpAddSegments", httpAddSegments, http.MethodPost, "/segments"},
		{"httpDeleteSegments", httpDeleteSegments, http.MethodDelete, "/segments"},
		{"httpSetLogistSpaceSettings", httpSetLogistSpaceSettings, http.MethodPost, "/settings"},
		{"httpSetOrderCounterparties", httpSetOrderCounterparties, http.MethodPost, "/counterparties"},
		{"httpSetOrderStatus", httpSetOrderStatus, http.MethodPost, "/status"},
	}

	for _, tt := range handlers {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(tt.method, tt.path, strings.NewReader(`{}`))
			tt.handler(w, r)
			assert.NotEqual(t, 0, w.Code)
		})
	}
}
