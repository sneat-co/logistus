package dto4logist

import (
	"fmt"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/modules/contactus/dto4contactus"
	"github.com/sneat-co/sneat-go-core/modules/teamus/dto4teamus"
)

// CreateCounterpartyRequest defines a request to create a new counterparty
type CreateCounterpartyRequest struct {
	dto4teamus.TeamRequest
	dbmodels.WithRoles
	Company dto4contactus.CreateCompanyRequest `json:"company"`
}

// Validate returns error if request is invalid
func (v CreateCounterpartyRequest) Validate() error {
	if err := v.TeamRequest.Validate(); err != nil {
		return err
	}
	if err := v.Company.Validate(); err != nil {
		return err
	}
	if err := v.WithRoles.Validate(); err != nil {
		return fmt.Errorf("%w: %v", facade.ErrBadRequest, err.Error())
	}
	return nil
}
