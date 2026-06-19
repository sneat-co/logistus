package api4logist

import (
	"context"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-mod-logistus/go/logistus/dto4logist"
	"github.com/sneat-co/sneat-mod-logistus/go/logistus/facade4logist"
	"net/http"
)

var createCounterparty = facade4logist.CreateCounterparty

func httpCreateCounterparty(w http.ResponseWriter, r *http.Request) {
	var request dto4logist.CreateCounterpartyRequest
	handler := func(ctx context.Context, userCtx facade.User) (interface{}, error) {
		return createCounterparty(ctx, userCtx, request)
	}
	apicore.HandleAuthenticatedRequestWithBody(w, r, &request, handler, http.StatusOK, defaultJsonWithAuthRequired)
}
