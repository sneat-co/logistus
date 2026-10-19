package facade4logist

import (
	"errors"
	"testing"

	"github.com/sneat-co/contactus/backend/dal4contactus"
	"github.com/sneat-co/contactus/backend/dbo4contactus"
	"github.com/sneat-co/contactus/backend/dto4contactus"
	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestCreateCounterparty_MissingRoles verifies CreateCounterparty rejects a request with no roles
// before any DB access.
func TestCreateCounterparty_MissingRoles(t *testing.T) {
	_, err := CreateCounterparty(nil, dto4logist.CreateCounterpartyRequest{})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "company.roles")
}

func TestCreateCounterparty_CreateContactError(t *testing.T) {
	orig := createContact
	defer func() { createContact = orig }()

	createContact = func(ctx facade.ContextWithUser, userCanBeNonSpaceMember bool, request dto4contactus.CreateContactRequest) (dal4contactus.ContactEntry, error) {
		return dal4contactus.ContactEntry{}, errors.New("simulated create contact error")
	}

	req := dto4logist.CreateCounterpartyRequest{}
	req.Roles = []string{string(dbo4logist.CompanyRoleDispatcher)}
	_, err := CreateCounterparty(nil, req)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "simulated create contact error")
}

func TestCreateCounterparty_Success(t *testing.T) {
	orig := createContact
	defer func() { createContact = orig }()

	contactDbo := &dbo4contactus.ContactDbo{}
	contactDbo.Title = "Company 1"
	dummyContact := dal4contactus.NewContactEntryWithData("space1", "c123", contactDbo)
	createContact = func(ctx facade.ContextWithUser, userCanBeNonSpaceMember bool, request dto4contactus.CreateContactRequest) (dal4contactus.ContactEntry, error) {
		return dummyContact, nil
	}

	req := dto4logist.CreateCounterpartyRequest{}
	req.Roles = []string{string(dbo4logist.CompanyRoleDispatcher)}
	resp, err := CreateCounterparty(nil, req)
	require.NoError(t, err)
	assert.Equal(t, "c123", resp.ID)
	require.NotNil(t, resp.Data)
	assert.Equal(t, "Company 1", resp.Data.Title)
}
