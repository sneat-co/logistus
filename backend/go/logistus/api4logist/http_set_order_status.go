package api4logist

import (
	"context"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-mod-logistus/go/logistus/dto4logist"
	"github.com/sneat-co/sneat-mod-logistus/go/logistus/facade4logist"
	"net/http"
)

var setOrderStatus = facade4logist.SetOrderStatus

func httpSetOrderStatus(w http.ResponseWriter, r *http.Request) {
	var request dto4logist.SetOrderStatusRequest
	handler := func(ctx context.Context, userCtx facade.User) (interface{}, error) {
		return nil, setOrderStatus(ctx, userCtx, request)
	}
	apicore.HandleAuthenticatedRequestWithBody(w, r, &request, handler, http.StatusNoContent, defaultJsonWithAuthRequired)
}
