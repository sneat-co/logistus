package api4logist

import (
	"context"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-mod-logistus/go/logistus/dto4logist"
	"github.com/sneat-co/sneat-mod-logistus/go/logistus/facade4logist"
	"net/http"
)

var deleteOrderCounterparty = facade4logist.DeleteOrderCounterparty

func httpDeleteOrderCounterparty(w http.ResponseWriter, r *http.Request) {
	var request dto4logist.DeleteOrderCounterpartyRequest
	handler := func(ctx context.Context, userCtx facade.User) (interface{}, error) {
		return nil, deleteOrderCounterparty(ctx, userCtx, request)
	}
	apicore.HandleAuthenticatedRequestWithBody(w, r, &request, handler, http.StatusNoContent, defaultJsonWithAuthRequired)
}
