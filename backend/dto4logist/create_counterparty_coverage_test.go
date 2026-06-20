package dto4logist

import (
	"testing"

	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/sneat-core-modules/contactus/dto4contactus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validCreateCounterpartyRequest() CreateCounterpartyRequest {
	v := CreateCounterpartyRequest{
		SpaceRequest: dto4spaceus.ValidSpaceRequest(),
		Company: dto4contactus.CreateCompanyRequest{
			Title:     "Acme",
			CountryID: "IE",
		},
	}
	v.Roles = []string{string(dbo4logist.CompanyRoleBuyer)}
	return v
}

func TestCreateCounterpartyRequest_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, validCreateCounterpartyRequest().Validate())
	})
	t.Run("bad_space_request", func(t *testing.T) {
		v := validCreateCounterpartyRequest()
		v.SpaceID = ""
		assert.Error(t, v.Validate())
	})
	t.Run("invalid_company", func(t *testing.T) {
		v := validCreateCounterpartyRequest()
		v.Company.Title = ""
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "title")
	})
	t.Run("invalid_roles", func(t *testing.T) {
		v := validCreateCounterpartyRequest()
		v.Roles = []string{" spaced "}
		assert.Error(t, v.Validate())
	})
}
