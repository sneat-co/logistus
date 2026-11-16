package facade4logist

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/contactus/backend/dal4contactus"
	"github.com/sneat-co/contactus/backend/dbo4contactus"
	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/sneat-core-modules/linkage/dbo4linkage"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/briefs4contactus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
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
	spaceEntry.Data.Type = coretypes.SpaceTypePersonal
	spaceEntry.Data.Status = "active"
	spaceEntry.Data.Version = 1
	spaceEntry.Data.UpdatedAt = time.Now()
	spaceEntry.Data.UpdatedBy = "u1"
	spaceEntry.Data.CreatedFields = dbmodels.NewWithModified(time.Now(), "u1").CreatedFields
	spaceWorkerParams := dal4spaceus.NewSpaceWorkerParams(facade.NewUserContext("u1"), logistTestSpaceID)
	spaceWorkerParams.Space = spaceEntry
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
	assert.True(t, params.Space.Record.HasChanged(), "the space worker applies SpaceUpdates only to a record marked as changed")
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

func TestSetLogistSpaceSettingsTx_CreateContactPath(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	ctx := facade.NewContextWithUserID(context.Background(), "u1")
	request := newLogistSettingsRequest("VAT123")

	err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		space := dbo4spaceus.NewSpaceEntry(logistTestSpaceID)
		space.Data.UserIDs = []string{"u1"}
		space.Data.CountryID = "IE"
		space.Data.Title = "Test Space"
		space.Data.Type = coretypes.SpaceTypePersonal
		space.Data.Status = "active"
		space.Data.Version = 1
		space.Data.UpdatedAt = time.Now()
		space.Data.UpdatedBy = "u1"
		space.Data.CreatedFields = dbmodels.NewWithModified(time.Now(), "u1").CreatedFields
		if err := tx.Insert(txCtx, space.Record); err != nil {
			return err
		}
		contactusSpace := dal4contactus.NewContactusSpaceEntry(logistTestSpaceID)
		return tx.Insert(txCtx, contactusSpace.Record)
	})
	require.NoError(t, err)

	err = db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		params := newLogistWorkerParams("IE")
		return setLogistSpaceSettingsTx(txCtx, request, tx, params)
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to create team contact record")
}

func TestSetLogistSpaceSettingsTx_UpdateContactPath(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	ctx := facade.NewContextWithUserID(context.Background(), "u1")
	request := newLogistSettingsRequest("VAT-NEW")

	err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		seedTeamContact(txCtx, t, tx, "VAT-OLD", []string{string(dbo4logist.CompanyRoleDispatcher)})
		return nil
	})
	require.NoError(t, err)

	err = db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		params := newLogistWorkerParams("IE")
		return setLogistSpaceSettingsTx(txCtx, request, tx, params)
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to update team contact record")
}

func TestSetLogistSpaceSettingsTx_LogistSpaceExistsUpdate(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	ctx := context.Background()
	request := newLogistSettingsRequest("VAT123")
	request.OrderNumberPrefix = "ORD2"

	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		seedTeamContact(ctx, t, tx, "VAT123", []string{string(dbo4logist.CompanyRoleDispatcher)})
		logistSpace := dbo4logist.NewLogistSpaceEntry(logistTestSpaceID)
		logistSpace.Data.ContactID = logistTestSpaceID
		logistSpace.Data.OrderNumberPrefix = "OLD"
		logistSpace.Data.Roles = []string{string(dbo4logist.CompanyRoleDispatcher)}
		logistSpace.Data.UserIDs = []string{"u1"}
		return tx.Insert(ctx, logistSpace.Record)
	})
	require.NoError(t, err)

	err = db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		params := newLogistWorkerParams("IE")
		return setLogistSpaceSettingsTx(ctx, request, tx, params)
	})
	require.NoError(t, err)
}

func TestSetLogistSpaceSettings_Public(t *testing.T) {
	t.Run("invalid_request", func(t *testing.T) {
		ctx := facade.NewContextWithUserID(context.Background(), "u1")
		err := SetLogistSpaceSettings(ctx, dto4logist.SetLogistSpaceSettingsRequest{})
		require.Error(t, err)
	})

	t.Run("valid_request", func(t *testing.T) {
		db := sneatcoretesting.NewMemoryDB()
		baseCtx := facade.WithSneatDB(context.Background(), db)
		ctx := facade.NewContextWithUser(baseCtx, facade.NewUserContext("u1"))

		err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
			space := dbo4spaceus.NewSpaceEntry(logistTestSpaceID)
			space.Data.UserIDs = []string{"u1"}
			space.Data.CountryID = "IE"
			space.Data.Title = "Test Space"
			space.Data.Type = coretypes.SpaceTypePersonal
			space.Data.Status = "active"
			space.Data.Version = 1
			space.Data.UpdatedAt = time.Now()
			space.Data.UpdatedBy = "u1"
			space.Data.CreatedFields = dbmodels.NewWithModified(time.Now(), "u1").CreatedFields
			if err := tx.Insert(ctx, space.Record); err != nil {
				return err
			}
			seedTeamContact(ctx, t, tx, "VAT123", []string{string(dbo4logist.CompanyRoleDispatcher)})
			return nil
		})
		require.NoError(t, err)

		request := newLogistSettingsRequest("VAT123")
		err = SetLogistSpaceSettings(ctx, request)
		require.NoError(t, err)
	})

	// sneat-co/logistus#36: a system Space admits any signed-in user at the
	// runner, so the facade itself must refuse a non-member, unwrapped.
	t.Run("system_space_non_member", func(t *testing.T) {
		db := sneatcoretesting.NewMemoryDB()
		baseCtx := facade.WithSneatDB(context.Background(), db)
		ctx := facade.NewContextWithUser(baseCtx, facade.NewUserContext("outsider"))
		space := dbo4spaceus.NewSpaceEntry(logistTestSpaceID)
		space.Data.UserIDs = []string{"u1"}
		space.Data.CountryID = "GB"
		space.Data.Title = "Test Space"
		space.Data.Type = coretypes.SpaceTypeSystem
		space.Data.Status = "active"
		space.Data.Version = 1
		space.Data.UpdatedAt = time.Now()
		space.Data.UpdatedBy = "u1"
		space.Data.CreatedFields = dbmodels.NewWithModified(time.Now(), "u1").CreatedFields
		require.NoError(t, db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
			return tx.Insert(ctx, space.Record)
		}))

		err := SetLogistSpaceSettings(ctx, newLogistSettingsRequest("VAT123"))
		require.Equal(t, dal4spaceus.ErrNotSpaceMember, err)

		stored := dbo4spaceus.NewSpaceEntry(logistTestSpaceID)
		require.NoError(t, db.Get(context.Background(), stored.Record))
		assert.Equal(t, "GB", stored.Data.CountryID, "a refused request must not write the Space")
	})
}

type errorGetTx struct {
	dal.ReadwriteTransaction
}

func (e *errorGetTx) Get(ctx context.Context, record dalrecord.Record) error {
	return errors.New("simulated get failure")
}

type errorOnSecondGetTx struct {
	dal.ReadwriteTransaction
	count int
}

func (e *errorOnSecondGetTx) Get(ctx context.Context, r dalrecord.Record) error {
	e.count++
	if e.count == 1 {
		return dalrecord.ErrRecordNotFound
	}
	return errors.New("simulated contact get failure")
}

func TestSetLogistSpaceSettingsTx_Errors(t *testing.T) {
	ctx := context.Background()

	t.Run("get_logist_space_error", func(t *testing.T) {
		db := sneatcoretesting.NewMemoryDB()
		err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			params := newLogistWorkerParams("IE")
			badTx := &errorGetTx{ReadwriteTransaction: tx}
			return setLogistSpaceSettingsTx(txCtx, newLogistSettingsRequest("VAT123"), badTx, params)
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "simulated get failure")
	})

	t.Run("get_contact_error", func(t *testing.T) {
		db := sneatcoretesting.NewMemoryDB()
		err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			params := newLogistWorkerParams("IE")
			badTx := &errorOnSecondGetTx{ReadwriteTransaction: tx}
			return setLogistSpaceSettingsTx(txCtx, newLogistSettingsRequest("VAT123"), badTx, params)
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get contact record")
	})

	t.Run("loaded_logist_space_invalid", func(t *testing.T) {
		db := sneatcoretesting.NewMemoryDB()
		err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			seedTeamContact(txCtx, t, tx, "VAT123", []string{string(dbo4logist.CompanyRoleDispatcher)})
			logistSpace := dbo4logist.NewLogistSpaceEntry(logistTestSpaceID)
			logistSpace.Data.ContactID = " untrimmed " // invalid
			logistSpace.Data.OrderNumberPrefix = "ORD"
			logistSpace.Data.Roles = []string{string(dbo4logist.CompanyRoleDispatcher)}
			logistSpace.Data.UserIDs = []string{"u1"}
			// bypass validation on insert using dal.WithoutValidation
			return dal.WithoutValidation(tx).Insert(txCtx, logistSpace.Record)
		})
		require.NoError(t, err)

		err = db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			params := newLogistWorkerParams("IE")
			return setLogistSpaceSettingsTx(txCtx, newLogistSettingsRequest("VAT123"), tx, params)
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "loaded logistus team recod is not valid")
	})

	t.Run("invalid_before_saving", func(t *testing.T) {
		db := sneatcoretesting.NewMemoryDB()
		err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			seedTeamContact(txCtx, t, tx, "VAT123", []string{"unknown-role"})
			logistSpace := dbo4logist.NewLogistSpaceEntry(logistTestSpaceID)
			logistSpace.Data.ContactID = logistTestSpaceID
			logistSpace.Data.OrderNumberPrefix = "OLD"
			logistSpace.Data.Roles = []string{string(dbo4logist.CompanyRoleDispatcher)}
			logistSpace.Data.UserIDs = []string{"u1"}
			return tx.Insert(txCtx, logistSpace.Record)
		})
		require.NoError(t, err)

		err = db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			params := newLogistWorkerParams("IE")
			req := newLogistSettingsRequest("VAT123")
			req.Roles = []dbo4logist.LogistSpaceRole{"unknown-role"} // not a known role, invalidates logistSpace before saving
			return setLogistSpaceSettingsTx(txCtx, req, tx, params)
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "logistus team recod is not valid before saving")
	})

	t.Run("insert_logist_space_error", func(t *testing.T) {
		db := sneatcoretesting.NewMemoryDB()
		err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			seedTeamContact(txCtx, t, tx, "VAT123", []string{string(dbo4logist.CompanyRoleDispatcher)})
			return nil
		})
		require.NoError(t, err)

		err = db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			params := newLogistWorkerParams("IE")
			failTx := &failingInsertTx{ReadwriteTransaction: tx}
			return setLogistSpaceSettingsTx(txCtx, newLogistSettingsRequest("VAT123"), failTx, params)
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to insert logistus team record")
	})

	t.Run("update_logist_space_error", func(t *testing.T) {
		db := sneatcoretesting.NewMemoryDB()
		err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			seedTeamContact(txCtx, t, tx, "VAT123", []string{string(dbo4logist.CompanyRoleDispatcher)})
			logistSpace := dbo4logist.NewLogistSpaceEntry(logistTestSpaceID)
			logistSpace.Data.ContactID = logistTestSpaceID
			logistSpace.Data.OrderNumberPrefix = "OLD"
			logistSpace.Data.Roles = []string{string(dbo4logist.CompanyRoleDispatcher)}
			logistSpace.Data.UserIDs = []string{"u1"}
			return tx.Insert(txCtx, logistSpace.Record)
		})
		require.NoError(t, err)

		err = db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			params := newLogistWorkerParams("IE")
			req := newLogistSettingsRequest("VAT123")
			req.OrderNumberPrefix = "NEW"
			failTx := &failingUpdateTx{ReadwriteTransaction: tx}
			return setLogistSpaceSettingsTx(txCtx, req, failTx, params)
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to update logistus team record")
	})
}

type failingInsertTx struct {
	dal.ReadwriteTransaction
}

func (f *failingInsertTx) Insert(ctx context.Context, record dalrecord.Record, opts ...dal.InsertOption) error {
	return errors.New("simulated insert failure")
}
