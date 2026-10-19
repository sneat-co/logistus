package facade4logist

import (
	"github.com/sneat-co/contactus/backend/dal4contactus"
	"github.com/sneat-co/contactus/backend/dto4contactus"
	"github.com/sneat-co/contactus/backend/facade4contactus"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/strongo/validation"
)

var createContact = facade4contactus.CreateContact

// CreateCounterparty creates a new counterparty
func CreateCounterparty(
	ctx facade.ContextWithUser,
	request dto4logist.CreateCounterpartyRequest,
) (
	response dto4contactus.CreateContactResponse, err error,
) {
	if len(request.Roles) == 0 {
		return response, validation.NewErrRequestIsMissingRequiredField("company.roles")
	}
	createContactRequest := dto4contactus.CreateContactRequest{
		SpaceRequest: request.SpaceRequest,
		Company:      &request.Company,
	}
	var contact dal4contactus.ContactEntry
	if contact, err = createContact(ctx, false, createContactRequest); err != nil {
		return
	}
	response.ID = contact.ID
	response.Data = contact.Data
	return
}
