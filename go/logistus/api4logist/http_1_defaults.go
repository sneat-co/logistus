package api4logist

import (
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/apicore/verify"
)

var defaultWithAuthRequired = verify.Request(
	verify.MinimumContentLength(apicore.MinJSONRequestSize),
	verify.MaximumContentLength(10*apicore.KB),
	verify.AuthenticationRequired(true),
)
