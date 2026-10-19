package facade4logist

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	"github.com/dal-go/dalgo/mocks/mock_dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/contactus/backend/dal4contactus"
	"github.com/sneat-co/contactus/backend/dbo4contactus"
	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/sneat-core-modules/linkage/dbo4linkage"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
)

const txTestSpaceID coretypes.SpaceID = "space1"

// seedContact inserts a contact record so that addContactsFromCounterparties can load it.
func seedContact(ctx context.Context, t *testing.T, tx dal.ReadwriteTransaction, contactID, title, countryID string) {
	t.Helper()
	contact := dal4contactus.NewContactEntry(txTestSpaceID, contactID)
	contact.Data.Type = "company"
	contact.Data.Title = title
	contact.Data.CountryID = countryID
	contact.Data.Status = "active"
	contact.Data.CreatedFields = dbmodels.NewWithModified(time.Now(), "u1").CreatedFields
	contact.Data.RelatedIDs = []string{dbo4linkage.NoRelatedID}
	require.NoError(t, tx.Insert(ctx, contact.Record))
}

func spaceRequestFor(spaceID coretypes.SpaceID) dto4spaceus.SpaceRequest {
	return dto4spaceus.NewSpaceRequest(spaceID)
}

func newSpaceParams() *dal4spaceus.SpaceWorkerParams {
	space := dbo4spaceus.NewSpaceEntry(txTestSpaceID)
	space.Data = &dbo4spaceus.SpaceDbo{
		WithUserIDs: dbmodels.WithUserIDs{UserIDs: []string{"u1"}},
	}
	params := dal4spaceus.NewSpaceWorkerParams(facade.NewUserContext("u1"), txTestSpaceID)
	params.Space = space
	return params
}

func validCreateOrderRequest() dto4logist.CreateOrderRequest {
	return dto4logist.CreateOrderRequest{
		SpaceRequest: spaceRequestFor(txTestSpaceID),
		Order: dbo4logist.OrderBase{
			Status:    dbo4logist.OrderStatusActive,
			Direction: dbo4logist.OrderDirectionExport,
			WithCounterparties: dbo4logist.WithCounterparties{
				Counterparties: []*dbo4logist.OrderCounterparty{
					{ContactID: "c1", Role: dbo4logist.CounterpartyRoleBuyer, CountryID: "IE", Title: "Buyer 1"},
				},
			},
		},
		NumberOfContainers: map[string]int{dbo4logist.ContainerType20ft: 2},
	}
}

// seedLogistSpace inserts a valid LogistSpace record with the given prefix and last order number.
func seedLogistSpace(ctx context.Context, t *testing.T, tx dal.ReadwriteTransaction, prefix string, lastNumber int) {
	t.Helper()
	logistSpace := dbo4logist.NewLogistSpaceEntry(txTestSpaceID)
	logistSpace.Data.UserIDs = []string{"u1"}
	logistSpace.Data.Roles = []string{string(dbo4logist.CompanyRoleBuyer)}
	logistSpace.Data.OrderCounters = map[string]dbo4logist.OrderCounter{
		"all": {Prefix: prefix, LastNumber: lastNumber},
	}
	require.NoError(t, logistSpace.Data.Validate())
	require.NoError(t, tx.Insert(ctx, logistSpace.Record))
}

// TestCreateOrderTxWorker_CreatesOrderAndContacts drives createOrderTxWorker end-to-end against an
// in-memory DB, asserting the persisted order, derived contacts, containers and returned brief.
func TestCreateOrderTxWorker_CreatesOrderAndContacts(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	params := newSpaceParams()
	request := validCreateOrderRequest()

	var orderBrief *dbo4logist.OrderBrief
	require.NoError(t, db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		seedLogistSpace(ctx, t, tx, "", 0)
		seedContact(ctx, t, tx, "c1", "Buyer 1", "IE")
		return nil
	}))
	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) (err error) {
		orderBrief, err = createOrderTxWorker(ctx, tx, params, "u1", request)
		return err
	})
	require.NoError(t, err)
	require.NotNil(t, orderBrief)

	// First order from a zeroed counter => number "1" with empty prefix.
	assert.Equal(t, "1", orderBrief.ID)
	assert.Equal(t, dbo4logist.OrderStatusActive, orderBrief.Status)
	assert.Equal(t, dbo4logist.OrderDirection(dbo4logist.OrderDirectionExport), orderBrief.Direction)

	// Order should be persisted and loadable from DB.
	order := dbo4logist.NewOrder(txTestSpaceID, orderBrief.ID)
	require.NoError(t, db.Get(ctx, order.Record))
	assert.True(t, order.Record.Exists())
	assert.Equal(t, 2, len(order.Dto.Containers))
	assert.Equal(t, []string{"u1"}, order.Dto.UserIDs)
	// A contact was added from the buyer counterparty.
	_, contact := order.Dto.GetContactByID("c1")
	require.NotNil(t, contact)
	assert.Equal(t, "Buyer 1", contact.Title)
}

// TestCreateOrderTxWorker_IncrementsExistingCounterAndPrefix verifies that when a LogistSpace
// already has a prefix and counter, it is incremented (via Update) and the prefix is applied.
func TestCreateOrderTxWorker_IncrementsExistingCounterAndPrefix(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	params := newSpaceParams()
	request := validCreateOrderRequest()

	var orderBrief *dbo4logist.OrderBrief
	require.NoError(t, db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		seedLogistSpace(ctx, t, tx, "ORD", 41)
		seedContact(ctx, t, tx, "c1", "Buyer 1", "IE")
		return nil
	}))
	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) (err error) {
		orderBrief, err = createOrderTxWorker(ctx, tx, params, "u1", request)
		return err
	})
	require.NoError(t, err)
	require.NotNil(t, orderBrief)
	// Counter was 41 => new order gets number 42 with the configured prefix.
	assert.Equal(t, "ORD42", orderBrief.ID)
}

// TestCreateOrderTxWorker_FailsWhenCounterpartyContactMissing verifies that when a referenced
// counterparty contact does not exist, the contact derived from it is empty and the order fails
// validation before being inserted.
func TestCreateOrderTxWorker_FailsWhenCounterpartyContactMissing(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	params := newSpaceParams()
	request := validCreateOrderRequest()

	require.NoError(t, db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		seedLogistSpace(ctx, t, tx, "", 0)
		return nil
	}))
	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) (err error) {
		// Note: contact "c1" is intentionally NOT seeded.
		_, err = createOrderTxWorker(ctx, tx, params, "u1", request)
		return err
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "order record is not valid before insert")
}

// TestFillOrderDtoFromRequest_WithRoute verifies that origin, destination and transit-point
// countries are accumulated into CountryIDs.
func TestFillOrderDtoFromRequest_WithRoute(t *testing.T) {
	orderDto := &dbo4logist.OrderDbo{}
	request := dto4logist.CreateOrderRequest{
		Order: dbo4logist.OrderBase{
			Route: &dbo4logist.OrderRoute{
				Origin:      dbo4logist.TransitPoint{CountryID: "IE"},
				Destination: dbo4logist.TransitPoint{CountryID: "ES"},
				TransitPoints: []*dbo4logist.TransitPoint{
					{CountryID: "FR"},
				},
			},
		},
	}
	params := newSpaceParams()
	fillOrderDtoFromRequest(orderDto, request, params, "u1")

	assert.Contains(t, orderDto.CountryIDs, "IE")
	assert.Contains(t, orderDto.CountryIDs, "IE:origin")
	assert.Contains(t, orderDto.CountryIDs, "ES")
	assert.Contains(t, orderDto.CountryIDs, "ES:destination")
	assert.Contains(t, orderDto.CountryIDs, "FR")
	assert.Contains(t, orderDto.CountryIDs, "FR:transit")
	assert.Equal(t, dbo4logist.OrderStatusActive, orderDto.Status)
	assert.Equal(t, []coretypes.SpaceID{txTestSpaceID}, orderDto.SpaceIDs)
	assert.Equal(t, "u1", orderDto.CreatedBy)
}

// TestCreateOrder_EndToEnd drives the public CreateOrder by stubbing the space-worker runner with
// an in-memory transaction, asserting the returned order brief.
func TestCreateOrder_EndToEnd(t *testing.T) {
	orig := dal4spaceus.RunSpaceWorkerWithUserContext
	defer func() { dal4spaceus.RunSpaceWorkerWithUserContext = orig }()

	ctx := facade.NewContextWithUserID(context.Background(), "u1")
	db := sneatcoretesting.NewMemoryDB()
	require.NoError(t, db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		seedLogistSpace(txCtx, t, tx, "", 0)
		seedContact(txCtx, t, tx, "c1", "Buyer 1", "IE")
		return nil
	}))
	dal4spaceus.RunSpaceWorkerWithUserContext = func(ctx facade.ContextWithUser, spaceID coretypes.SpaceID, worker func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4spaceus.SpaceWorkerParams) error) error {
		return db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			ctxWithUser := facade.NewContextWithUser(txCtx, ctx.User())
			return worker(ctxWithUser, tx, newSpaceParams())
		})
	}

	orderBrief, err := CreateOrder(ctx, validCreateOrderRequest())
	require.NoError(t, err)
	require.NotNil(t, orderBrief)
	assert.Equal(t, "1", orderBrief.ID)
}

// TestAddContactsFromCounterparties_PanicsWhenNoCounterparties asserts the documented invariant
// that a new order must have at least one counterparty.
func TestAddContactsFromCounterparties_PanicsWhenNoCounterparties(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	order := &dbo4logist.OrderDbo{}

	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		assert.PanicsWithValue(t,
			"at least 1 counterparty should be added to a new order",
			func() { _ = addContactsFromCounterparties(ctx, tx, txTestSpaceID, order) },
		)
		return nil
	})
	require.NoError(t, err)
}

// TestAddContactsFromCounterparties_DeduplicatesContacts verifies that two counterparties pointing
// at the same contact produce a single OrderContact.
func TestAddContactsFromCounterparties_DeduplicatesContacts(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()

	order := &dbo4logist.OrderDbo{
		OrderBase: dbo4logist.OrderBase{
			WithCounterparties: dbo4logist.WithCounterparties{
				Counterparties: []*dbo4logist.OrderCounterparty{
					{ContactID: "c1", Role: dbo4logist.CounterpartyRoleBuyer, CountryID: "IE", Title: "Buyer 1"},
					{ContactID: "c1", Role: dbo4logist.CounterpartyRoleConsignee, CountryID: "IE", Title: "Buyer 1"},
				},
			},
		},
	}

	require.NoError(t, db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		seedContact(ctx, t, tx, "c1", "Buyer 1", "IE")
		return nil
	}))
	err := db.RunReadwriteTransaction(ctx, func(ctx context.Context, tx dal.ReadwriteTransaction) error {
		return addContactsFromCounterparties(ctx, tx, txTestSpaceID, order)
	})
	require.NoError(t, err)
	assert.Equal(t, 1, len(order.Contacts))
}

func TestCreateOrderTxWorker_NewLogistSpace(t *testing.T) {
	ctx := context.Background()
	db := sneatcoretesting.NewMemoryDB()
	require.NoError(t, db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		seedContact(txCtx, t, tx, "c1", "Buyer 1", "IE")
		return nil
	}))
	params := newSpaceParams()
	err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		orderBrief, err := createOrderTxWorker(txCtx, tx, params, "u1", validCreateOrderRequest())
		require.NoError(t, err)
		require.NotNil(t, orderBrief)
		assert.Equal(t, "1", orderBrief.ID)
		return nil
	})
	require.NoError(t, err)
}

func TestCreateOrderTxWorker_Errors(t *testing.T) {
	ctx := context.Background()
	params := newSpaceParams()
	req := validCreateOrderRequest()

	t.Run("load_logist_space_error", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db load error"))

		_, err := createOrderTxWorker(ctx, tx, params, "u1", req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to load logistus team record")
	})

	t.Run("invalid_logist_space_loaded", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			ls := r.Data().(*dbo4logist.LogistSpaceDbo)
			ls.Roles = []string{"invalid_role"}
			ls.UserIDs = []string{"u1"}
			r.SetError(nil)
			return nil
		})

		_, err := createOrderTxWorker(ctx, tx, params, "u1", req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "logistus team record is not valid")
	})

	t.Run("add_contacts_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			ls := r.Data().(*dbo4logist.LogistSpaceDbo)
			ls.Roles = []string{string(dbo4logist.CompanyRoleDispatcher)}
			ls.UserIDs = []string{"u1"}
			r.SetError(nil)
			return nil
		})
		tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).Return(errors.New("getmulti simulated error"))

		_, err := createOrderTxWorker(ctx, tx, params, "u1", req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to add contacts from counterparties")
	})

	t.Run("update_logist_space_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			ls := r.Data().(*dbo4logist.LogistSpaceDbo)
			ls.Roles = []string{string(dbo4logist.CompanyRoleDispatcher)}
			ls.UserIDs = []string{"u1"}
			r.SetError(nil)
			return nil
		})
		tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, records []dalrecord.Record) error {
			for _, r := range records {
				c := r.Data().(*dbo4contactus.ContactDbo)
				c.Type = "company"
				c.Title = "Buyer 1"
				c.CountryID = "IE"
			}
			return nil
		})
		tx.EXPECT().Update(gomock.Any(), gomock.Any(), gomock.Any()).Return(errors.New("update error"))

		_, err := createOrderTxWorker(ctx, tx, params, "u1", req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to update logistus team record")
	})

	t.Run("insert_logist_space_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			r.SetError(dalrecord.ErrRecordNotFound)
			return dalrecord.ErrRecordNotFound
		})
		tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, records []dalrecord.Record) error {
			for _, r := range records {
				c := r.Data().(*dbo4contactus.ContactDbo)
				c.Type = "company"
				c.Title = "Buyer 1"
				c.CountryID = "IE"
			}
			return nil
		})
		tx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(errors.New("insert logist space error"))

		_, err := createOrderTxWorker(ctx, tx, params, "u1", req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to insert logistus team record")
	})

	t.Run("insert_order_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, r dalrecord.Record) error {
			r.SetError(dalrecord.ErrRecordNotFound)
			return dalrecord.ErrRecordNotFound
		})
		tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, records []dalrecord.Record) error {
			for _, r := range records {
				c := r.Data().(*dbo4contactus.ContactDbo)
				c.Type = "company"
				c.Title = "Buyer 1"
				c.CountryID = "IE"
			}
			return nil
		})
		tx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(nil).Times(1)
		tx.EXPECT().Insert(gomock.Any(), gomock.Any()).Return(errors.New("insert order error")).Times(1)

		_, err := createOrderTxWorker(ctx, tx, params, "u1", req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to insert order record")
	})

	t.Run("add_contacts_get_multi_fails", func(t *testing.T) {
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).Return(errors.New("getmulti error"))

		orderDto := &dbo4logist.OrderDbo{
			OrderBase: dbo4logist.OrderBase{
				WithCounterparties: dbo4logist.WithCounterparties{
					Counterparties: []*dbo4logist.OrderCounterparty{
						{ContactID: "c1", Role: dbo4logist.CounterpartyRoleBuyer},
					},
				},
			},
		}
		err := addContactsFromCounterparties(ctx, tx, txTestSpaceID, orderDto)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "failed to load contacts")
	})
}
