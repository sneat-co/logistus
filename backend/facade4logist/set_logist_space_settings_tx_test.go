package facade4logist

import (
	"context"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/sneat-co/contactus/backend/dal4contactus"
	"github.com/sneat-co/contactus/backend/dbo4contactus"
	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/sneat-core-modules/linkage/dbo4linkage"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/briefs4contactus"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const logistTestSpaceID = "space1"

func newLogistSettingsRequest(vatNumber string) dto4logist.SetLogistSpaceSettingsRequest {
	return dto4logist.SetLogistSpaceSettingsRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: logistTestSpaceID},
		Roles:        []dbo4logist.LogistSpaceRole{dbo4logist.CompanyRoleDispatcher},
		Address: dbmodels.Address{
			CountryID: "IE",
			Lines:     "1 Main St\nDublin",
		},
		VATNumber:         vatNumber,
		OrderNumberPrefix: "ORD",
	}
}

func newLogistWorkerParams(spaceCountryID string) *dal4spaceus.ModuleSpaceWorkerParams[*dbo4logist.LogistSpaceDbo] {
	spaceEntry := dbo4spaceus.NewSpaceEntry(logistTestSpaceID)
	spaceEntry.Data = &dbo4spaceus.SpaceDbo{
		WithUserIDs: dbmodels.WithUserIDs{UserIDs: []string{"u1"}},
	}
	spaceEntry.Data.CountryID = spaceCountryID
	spaceEntry.Data.Title = "Test Space"
	spaceWorkerParams := &dal4spaceus.SpaceWorkerParams{Space: spaceEntry}
	return &dal4spaceus.ModuleSpaceWorkerParams[*dbo4logist.LogistSpaceDbo]{
		SpaceWorkerParams: spaceWorkerParams,
		SpaceModuleEntry:  dbo4logist.NewLogistSpaceEntry(logistTestSpaceID),
	}
}

// seedTeamContact inserts an "active" company contact whose ID equals the space ID,
// plus the contactus space module record (required by UpdateContactTx/CreateContactTx).
func seedTeamContact(ctx context.Context, t *testing.T, tx dal.ReadwriteTransaction, vatNumber string, roles []string) {
	t.Helper()
	contact := dal4contactus.NewContactEntry(logistTestSpaceID, logistTestSpaceID)
	contact.Data.Status = "active"
	contact.Data.Type = briefs4contactus.ContactTypeCompany
	contact.Data.Title = "Test Space"
	contact.Data.CountryID = "IE"
	contact.Data.VATNumber = vatNumber
	contact.Data.Roles = roles
	contact.Data.CreatedAt = time.Now()
	contact.Data.CreatedBy = "u1"
	dbo4linkage.UpdateRelatedIDs(logistTestSpaceID, &contact.Data.WithRelated, &contact.Data.WithRelatedIDs)
	require.NoError(t, contact.Data.Validate())
	require.NoError(t, tx.Insert(ctx, contact.Record))

	contactusSpace := dal4contactus.NewContactusSpaceEntry(logistTestSpaceID)
	require.NoError(t, tx.Insert(ctx, contactusSpace.Record))
}

// TestSetLogistSpaceSettingsTx_UpdatePathNoContactChange exercises setLogistSpaceSettingsTx through
// the "contact already exists" branch where updateContact yields no updates (VAT and roles match),
// so the logist space record is inserted.
func TestSetLogistSpaceSettingsTx_UpdatePathNoContactChange(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	ctx := context.Background()
	request := newLogistSettingsRequest("VAT123")

	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		seedTeamContact(ctx, t, tx, "VAT123", []string{string(dbo4logist.CompanyRoleDispatcher)})
		return nil
	})
	require.NoError(t, err)

	err = db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		params := newLogistWorkerParams("IE")
		return setLogistSpaceSettingsTx(ctx, request, tx, params)
	})
	require.NoError(t, err)

	// Verify the logist space record was inserted with the expected ContactID and prefix.
	err = db.RunReadonlyTransaction(ctx, func(ctx context.Context, tx dal.ReadTransaction) error {
		logistSpace := dbo4logist.NewLogistSpaceEntry(logistTestSpaceID)
		if e := tx.Get(ctx, logistSpace.Record); e != nil {
			return e
		}
		assert.True(t, logistSpace.Record.Exists())
		assert.Equal(t, logistTestSpaceID, logistSpace.Data.ContactID)
		assert.Equal(t, "ORD", logistSpace.Data.OrderNumberPrefix)
		return nil
	})
	require.NoError(t, err)
}

// TestSetLogistSpaceSettingsTx_SpaceCountryChanged exercises the branch that records a space
// country update when request.Address.CountryID differs from the space's current country.
func TestSetLogistSpaceSettingsTx_SpaceCountryChanged(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	ctx := context.Background()
	request := newLogistSettingsRequest("VAT123")

	var params *dal4spaceus.ModuleSpaceWorkerParams[*dbo4logist.LogistSpaceDbo]
	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		seedTeamContact(ctx, t, tx, "VAT123", []string{string(dbo4logist.CompanyRoleDispatcher)})
		return nil
	})
	require.NoError(t, err)

	err = db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		params = newLogistWorkerParams("ES") // current space country differs from request "IE"
		return setLogistSpaceSettingsTx(ctx, request, tx, params)
	})
	require.NoError(t, err)

	assert.Equal(t, "IE", params.Space.Data.CountryID, "space country must be updated to request country")
	assert.NotEmpty(t, params.SpaceUpdates, "a countryID space update must be recorded")
}

func TestUpdateContact(t *testing.T) {
	request := newLogistSettingsRequest("VAT-NEW")

	t.Run("vat_and_roles_change", func(t *testing.T) {
		contact := &dbo4contactus.ContactDbo{}
		contact.VATNumber = "VAT-OLD"
		updates := updateContact(contact, request)
		assert.NotEmpty(t, updates)
		assert.Equal(t, "VAT-NEW", contact.VATNumber)
		assert.Contains(t, contact.Roles, string(dbo4logist.CompanyRoleDispatcher))
	})

	t.Run("no_change", func(t *testing.T) {
		contact := &dbo4contactus.ContactDbo{}
		contact.VATNumber = "VAT-NEW"
		contact.Roles = []string{string(dbo4logist.CompanyRoleDispatcher)}
		updates := updateContact(contact, request)
		assert.Empty(t, updates)
	})
}
