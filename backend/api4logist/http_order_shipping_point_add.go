package api4logist

import (
	"context"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/logistus/backend/facade4logist"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/facade"
	"net/http"
)

var addOrderShippingPoint = facade4logist.AddOrderShippingPoint

func httpAddOrderShippingPoint(w http.ResponseWriter, r *http.Request) {
	var request dto4logist.AddOrderShippingPointRequest
	handler := func(ctx context.Context, userCtx facade.User) (interface{}, error) {
		return addOrderShippingPoint(ctx, userCtx, request)
	}
	apicore.HandleAuthenticatedRequestWithBody(w, r, &request, handler, http.StatusOK, defaultJsonWithAuthRequired)
}
