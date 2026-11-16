package api4logist

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/contactus/backend/dal4contactus"
	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/logistus/backend/facade4logist"
	"github.com/sneat-co/sneat-core-modules/linkage/dbo4linkage"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/briefs4contactus"
	"github.com/sneat-co/sneat-go-core/apicore"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatauth"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/stretchr/testify/require"
)

// Issue sneat-co/logistus#36: RunModuleSpaceWorkerWithUserCtx admits any
// signed-in user to a `system` Space (per-record checks belong to the owning
// extension). SetLogistSpaceSettings writes the Space's countryID and the
// logist module data, so it must require real membership itself.

const (
	settingsSpaceID  = coretypes.SpaceID("s_logist_settings")
	settingsMember   = "member_user"
	settingsOutsider = "outsider_user"
	settingsVAT      = "VAT123"
)

// settingsWriteCountingDB counts every write made inside a read-write
// transaction; the route writes only transactionally.
type settingsWriteCountingDB struct {
	dal.DB
	writes int
}

func (c *settingsWriteCountingDB) RunReadwriteTransaction(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
	return c.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return f(ctx, &settingsWriteCountingTx{ReadwriteTransaction: tx, writes: &c.writes})
	}, options...)
}

// settingsWriteCountingTx counts writes. When discard is set it drops them
// instead of forwarding, which models an attempt that never commits.
type settingsWriteCountingTx struct {
	dal.ReadwriteTransaction
	writes  *int
	discard bool
}

func (t *settingsWriteCountingTx) Set(ctx context.Context, r dalrecord.Record) error {
	*t.writes++
	if t.discard {
		return nil
	}
	return t.ReadwriteTransaction.Set(ctx, r)
}

func (t *settingsWriteCountingTx) SetMulti(ctx context.Context, records []dalrecord.Record) error {
	*t.writes += len(records)
	if t.discard {
		return nil
	}
	return t.ReadwriteTransaction.SetMulti(ctx, records)
}

func (t *settingsWriteCountingTx) Insert(ctx context.Context, r dalrecord.Record, opts ...dal.InsertOption) error {
	*t.writes++
	if t.discard {
		return nil
	}
	return t.ReadwriteTransaction.Insert(ctx, r, opts...)
}

func (t *settingsWriteCountingTx) InsertMulti(ctx context.Context, records []dalrecord.Record, opts ...dal.InsertOption) error {
	*t.writes += len(records)
	if t.discard {
		return nil
	}
	return t.ReadwriteTransaction.InsertMulti(ctx, records, opts...)
}

func (t *settingsWriteCountingTx) Update(ctx context.Context, key *dalrecord.Key, updates []update.Update, preconditions ...dal.Precondition) error {
	*t.writes++
	if t.discard {
		return nil
	}
	return t.ReadwriteTransaction.Update(ctx, key, updates, preconditions...)
}

func (t *settingsWriteCountingTx) UpdateRecord(ctx context.Context, r dalrecord.Record, updates []update.Update, preconditions ...dal.Precondition) error {
	*t.writes++
	if t.discard {
		return nil
	}
	return t.ReadwriteTransaction.UpdateRecord(ctx, r, updates, preconditions...)
}

func (t *settingsWriteCountingTx) UpdateMulti(ctx context.Context, keys []*dalrecord.Key, updates []update.Update, preconditions ...dal.Precondition) error {
	*t.writes += len(keys)
	if t.discard {
		return nil
	}
	return t.ReadwriteTransaction.UpdateMulti(ctx, keys, updates, preconditions...)
}

func (t *settingsWriteCountingTx) Delete(ctx context.Context, key *dalrecord.Key) error {
	*t.writes++
	if t.discard {
		return nil
	}
	return t.ReadwriteTransaction.Delete(ctx, key)
}

func (t *settingsWriteCountingTx) DeleteMulti(ctx context.Context, keys []*dalrecord.Key) error {
	*t.writes += len(keys)
	if t.discard {
		return nil
	}
	return t.ReadwriteTransaction.DeleteMulti(ctx, keys)
}

// newSettingsFixture provisions, directly in the store, a Space of the given
// type whose only member is settingsMember, with its team company contact
// and the contactus module record, so a settings write takes the update path.
// The contact already has the requested VAT number and roles, so the write
// changes the Space's countryID and inserts the logist module record. No code path creates a system Space; this is the shape
// the platform may have provisioned in production.
func newSettingsFixture(t *testing.T, spaceType coretypes.SpaceType) dal.DB {
	t.Helper()
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	now := time.Now()
	spaceDbo := &dbo4spaceus.SpaceDbo{}
	spaceDbo.Type = spaceType
	spaceDbo.Title = "Logist settings space"
	spaceDbo.CountryID = "GB"
	spaceDbo.Status = dbmodels.StatusActive
	spaceDbo.UserIDs = []string{settingsMember}
	spaceDbo.CreatedBy = settingsMember
	spaceDbo.CreatedAt = now
	spaceDbo.UpdatedBy = settingsMember
	spaceDbo.UpdatedAt = now
	spaceDbo.Version = 1
	space := dbo4spaceus.NewSpaceEntryWithDbo(settingsSpaceID, spaceDbo)
	contact := dal4contactus.NewContactEntry(settingsSpaceID, string(settingsSpaceID))
	contact.Data.Status = dbmodels.StatusActive
	contact.Data.Type = briefs4contactus.ContactTypeCompany
	contact.Data.Title = spaceDbo.Title
	contact.Data.CountryID = "GB"
	contact.Data.VATNumber = settingsVAT
	contact.Data.Roles = []string{string(dbo4logist.CompanyRoleDispatcher)}
	contact.Data.CreatedAt = now
	contact.Data.CreatedBy = settingsMember
	dbo4linkage.UpdateRelatedIDs(settingsSpaceID, &contact.Data.WithRelated, &contact.Data.WithRelatedIDs)
	require.NoError(t, contact.Data.Validate())
	contactusSpace := dal4contactus.NewContactusSpaceEntry(settingsSpaceID)
	require.NoError(t, db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return tx.InsertMulti(ctx, []dalrecord.Record{space.Record, contact.Record, contactusSpace.Record})
	}))
	return db
}

func newSettingsRequest() dto4logist.SetLogistSpaceSettingsRequest {
	return dto4logist.SetLogistSpaceSettingsRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: settingsSpaceID},
		Roles:        []dbo4logist.LogistSpaceRole{dbo4logist.CompanyRoleDispatcher},
		Address: dbmodels.Address{
			CountryID: "IE",
			Lines:     "1 Main St\nDublin",
		},
		VATNumber:         settingsVAT,
		OrderNumberPrefix: "ORD",
	}
}

// settingsWritten reports whether any part of the settings write is in the
// store: the Space's countryID, the logist module record or a change to the
// team contact's VAT number.
func settingsWritten(t *testing.T, db dal.DB) bool {
	t.Helper()
	ctx := context.Background()
	space := dbo4spaceus.NewSpaceEntry(settingsSpaceID)
	require.NoError(t, db.Get(ctx, space.Record))
	logistSpace := dbo4logist.NewLogistSpaceEntry(settingsSpaceID)
	logistExists, err := db.Exists(ctx, logistSpace.Key)
	require.NoError(t, err)
	contact := dal4contactus.NewContactEntry(settingsSpaceID, string(settingsSpaceID))
	require.NoError(t, db.Get(ctx, contact.Record))
	return space.Data.CountryID != "GB" || logistExists || contact.Data.VATNumber != settingsVAT
}

func mockSettingsAuth(t *testing.T, uid string) {
	t.Helper()
	orig := apicore.GetAuthTokenFromHttpRequest
	t.Cleanup(func() { apicore.GetAuthTokenFromHttpRequest = orig })
	apicore.GetAuthTokenFromHttpRequest = func(r *http.Request, authRequired bool) (*sneatauth.Token, error) {
		return &sneatauth.Token{UID: uid}, nil
	}
}

func callSetLogistSpaceSettings(t *testing.T, db dal.DB, userID string) (*httptest.ResponseRecorder, *settingsWriteCountingDB) {
	t.Helper()
	mockSettingsAuth(t, userID)
	counting := &settingsWriteCountingDB{DB: db}
	body, err := json.Marshal(newSettingsRequest())
	require.NoError(t, err)
	r := httptest.NewRequest(http.MethodPost, RoutePathSetLogistSpaceSettings, bytes.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r = r.WithContext(facade.WithSneatDB(r.Context(), counting))
	w := httptest.NewRecorder()
	httpSetLogistSpaceSettings(w, r)
	return w, counting
}

func TestSetLogistSpaceSettings_SystemSpaceNonMemberIsRefusedWithoutWrites(t *testing.T) {
	db := newSettingsFixture(t, coretypes.SpaceTypeSystem)

	w, counting := callSetLogistSpaceSettings(t, db, settingsOutsider)

	require.Equal(t, http.StatusUnauthorized, w.Code, "body: %s", w.Body.String())
	require.Equal(t, dal4spaceus.ErrNotSpaceMember.Error(), w.Body.String())
	require.Zero(t, counting.writes, "a refused request must not write")
	require.False(t, settingsWritten(t, db), "the system Space must be unchanged")
}

func TestSetLogistSpaceSettings_MemberCanWrite(t *testing.T) {
	for _, spaceType := range []coretypes.SpaceType{coretypes.SpaceTypeSystem, coretypes.SpaceTypeFamily} {
		t.Run(string(spaceType), func(t *testing.T) {
			db := newSettingsFixture(t, spaceType)

			w, counting := callSetLogistSpaceSettings(t, db, settingsMember)

			require.Equal(t, http.StatusNoContent, w.Code, "body: %s", w.Body.String())
			require.NotZero(t, counting.writes)
			require.True(t, settingsWritten(t, db), "a member's write must land")
		})
	}
}

// An ordinary Space keeps refusing a non-member, now with the same answer as a
// system Space.
func TestSetLogistSpaceSettings_FamilySpaceNonMemberIsRefused(t *testing.T) {
	db := newSettingsFixture(t, coretypes.SpaceTypeFamily)

	w, counting := callSetLogistSpaceSettings(t, db, settingsOutsider)

	require.Equal(t, http.StatusUnauthorized, w.Code, "body: %s", w.Body.String())
	require.Equal(t, dal4spaceus.ErrNotSpaceMember.Error(), w.Body.String())
	require.Zero(t, counting.writes)
	require.False(t, settingsWritten(t, db))
}

type blankUser struct{}

func (blankUser) GetUserID() string { return " \t " }

// A blank user ID is refused before anything is written. At the HTTP edge
// sneat-go-core refuses it even earlier (facade.NewUserContext panics), so the
// refusal is checked at the facade, which is where the membership rule lives.
func TestSetLogistSpaceSettings_BlankUserIsRefused(t *testing.T) {
	db := newSettingsFixture(t, coretypes.SpaceTypeSystem)
	counting := &settingsWriteCountingDB{DB: db}
	ctx := facade.NewContextWithUser(facade.WithSneatDB(context.Background(), counting), blankUser{})

	err := facade4logist.SetLogistSpaceSettings(ctx, newSettingsRequest())

	require.ErrorIs(t, err, facade.ErrUnauthorized)
	require.Zero(t, counting.writes)
	require.False(t, settingsWritten(t, db))
}

// retryingDB runs the transaction worker twice, the way a datastore retries
// after a contention abort. The first attempt's writes are dropped (it never
// commits), and between the attempts the caller loses Space membership.
type retryingDB struct {
	dal.DB
	beforeRetry func()
	writes      int
}

func (d *retryingDB) RunReadwriteTransaction(ctx context.Context, f dal.RWTxWorker, options ...dal.TransactionOption) error {
	err := d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return f(ctx, &settingsWriteCountingTx{ReadwriteTransaction: tx, writes: &d.writes, discard: true})
	}, options...)
	if err != nil {
		return err
	}
	d.beforeRetry()
	return d.DB.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return f(ctx, &settingsWriteCountingTx{ReadwriteTransaction: tx, writes: &d.writes})
	}, options...)
}

// The membership check runs on every attempt, against that attempt's own read:
// a retry after the caller was removed is refused with the plain refusal and
// leaves nothing of the first attempt in the store.
func TestSetLogistSpaceSettings_RefusedRetryLeavesNoPartialData(t *testing.T) {
	db := newSettingsFixture(t, coretypes.SpaceTypeSystem)
	ctx := context.Background()
	retrying := &retryingDB{DB: db}
	retrying.beforeRetry = func() {
		require.NoError(t, db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
			return tx.Update(ctx, dbo4spaceus.NewSpaceKey(settingsSpaceID), []update.Update{
				update.ByFieldName("userIDs", []string{"someone_else"}),
			})
		}))
	}
	userCtx := facade.NewContextWithUser(facade.WithSneatDB(ctx, retrying), facade.NewUserContext(settingsMember))

	err := facade4logist.SetLogistSpaceSettings(userCtx, newSettingsRequest())

	require.Equal(t, dal4spaceus.ErrNotSpaceMember, err, "the refusal must not be wrapped")
	require.NotZero(t, retrying.writes, "the first attempt, as a member, must have tried to write")
	require.False(t, settingsWritten(t, db), "no partial data from the first attempt")
}
