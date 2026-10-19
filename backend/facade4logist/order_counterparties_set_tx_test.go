package facade4logist

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/mocks/mock_dal"
	dalrecord "github.com/dal-go/record"
	"github.com/sneat-co/contactus/backend/dbo4contactus"
	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/logistus/backend/mocks4logist"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dbo4spaceus"
	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/briefs4contactus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/models/dbmodels"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/strongo/strongoapp/with"
	"go.uber.org/mock/gomock"
)

func newCounterpartyParams(t *testing.T, order *dbo4logist.OrderDbo, userIDs []string) *OrderWorkerParams {
	t.Helper()
	order.SpaceID = "space1"
	order.SpaceIDs = []coretypes.SpaceID{"space1"}
	order.UserIDs = []string{"u1"}
	spaceEntry := dbo4spaceus.NewSpaceEntry("space1")
	spaceEntry.Data = &dbo4spaceus.SpaceDbo{
		WithUserIDs: dbmodels.WithUserIDs{UserIDs: userIDs},
	}
	return &OrderWorkerParams{
		SpaceWorkerParams: &dal4spaceus.SpaceWorkerParams{Space: spaceEntry},
		Order:             dbo4logist.NewOrderWithData("space1", "order1", order),
	}
}

func TestGetParentRoleByChildRole(t *testing.T) {
	assert.Equal(t, dbo4logist.CounterpartyRoleShippingLine, getParentRoleByChildRole(dbo4logist.CounterpartyRoleShip))
	assert.Equal(t, "", getParentRoleByChildRole(dbo4logist.CounterpartyRoleDispatchPoint))
}

func TestSetOrderCounterpartyTxWorker_Unauthorized(t *testing.T) {
	order := mocks4logist.ValidEmptyOrder(t)
	params := newCounterpartyParams(t, order, []string{"someoneElse"})
	tx := mocks4logist.MockTx(t)

	_, err := setOrderCounterpartyTxWorker(context.Background(), "u1", tx, params,
		dto4logist.SetOrderCounterpartiesRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Counterparties: []dto4logist.SetOrderCounterparty{
				{ContactID: mocks4logist.Dispatcher1ContactID, Role: dbo4logist.CounterpartyRoleDispatcher},
			},
		})
	assert.ErrorIs(t, err, facade.ErrUnauthorized)
}

func TestSetOrderCounterpartyTxWorker_EmptyCountryForNonShipRole(t *testing.T) {
	order := mocks4logist.ValidEmptyOrder(t)
	params := newCounterpartyParams(t, order, []string{"u1"})

	// A contact with an empty CountryID for a non-ship role must be rejected.
	tx := fillContactsTx(t, map[string]*dbo4contactus.ContactDbo{
		"noCountry": func() *dbo4contactus.ContactDbo {
			c := activeContact("No Country", briefs4contactus.ContactTypeCompany, "")
			c.CountryID = ""
			return c
		}(),
	})

	_, err := setOrderCounterpartyTxWorker(context.Background(), "u1", tx, params,
		dto4logist.SetOrderCounterpartiesRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Counterparties: []dto4logist.SetOrderCounterparty{
				{ContactID: "noCountry", Role: dbo4logist.CounterpartyRoleDispatcher},
			},
		})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "only contacts with type=ship can have empty country")
}

// fillContactsTx returns a tx whose GetMulti fills contact records from the provided map and whose
// Get fills a single contact record from the same map (used by setOrderCounterpartyParent).
func fillContactsTx(t *testing.T, contacts map[string]*dbo4contactus.ContactDbo) *mock_dal.MockReadwriteTransaction {
	t.Helper()
	ctrl := gomock.NewController(t)
	tx := mock_dal.NewMockReadwriteTransaction(ctrl)

	fill := func(record dalrecord.Record) {
		record.SetError(nil)
		switch record.Key().Collection() {
		case dbo4logist.OrdersCollection:
			record.Data().(*dbo4logist.OrderDbo).Status = "active"
		case dbo4contactus.SpaceContactsCollection:
			data, ok := contacts[record.Key().ID.(string)]
			if !ok {
				return // leave record empty (not found / no data)
			}
			*(record.Data().(*dbo4contactus.ContactDbo)) = *data
		}
	}

	tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, records []dalrecord.Record) error {
			for _, r := range records {
				fill(r)
			}
			return nil
		}).AnyTimes()
	tx.EXPECT().Get(gomock.Any(), gomock.Any()).DoAndReturn(
		func(_ context.Context, r dalrecord.Record) error {
			fill(r)
			return nil
		}).AnyTimes()
	return tx
}

func activeContact(title string, contactType briefs4contactus.ContactType, parentID string) *dbo4contactus.ContactDbo {
	c := &dbo4contactus.ContactDbo{}
	c.Status = "active"
	c.CountryID = "IE"
	c.CreatedAt = time.Now()
	c.CreatedBy = "u1"
	c.Type = contactType
	c.Title = title
	c.ParentID = parentID
	return c
}

func TestSetOrderCounterpartyTxWorker_AddsShipWithParentShippingLine(t *testing.T) {
	order := mocks4logist.ValidEmptyOrder(t)
	params := newCounterpartyParams(t, order, []string{"u1"})

	tx := fillContactsTx(t, map[string]*dbo4contactus.ContactDbo{
		"ship1":     activeContact("Ship One", briefs4contactus.ContactTypeCompany, "shipline1"),
		"shipline1": activeContact("Shipping Line One", briefs4contactus.ContactTypeCompany, ""),
	})

	result, err := setOrderCounterpartyTxWorker(context.Background(), "u1", tx, params,
		dto4logist.SetOrderCounterpartiesRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Counterparties: []dto4logist.SetOrderCounterparty{
				{ContactID: "ship1", Role: dbo4logist.CounterpartyRoleShip},
			},
		})
	assert.NoError(t, err)
	assert.True(t, params.Changed.Counterparties)

	// The new ship counterparty must be returned with a parent referencing the shipping line.
	assert.Len(t, result, 1)
	assert.Equal(t, "ship1", result[0].ContactID)
	assert.NotNil(t, result[0].Parent)
	assert.Equal(t, "shipline1", result[0].Parent.ContactID)
	assert.Equal(t, dbo4logist.CounterpartyRoleShippingLine, result[0].Parent.Role)

	// The order must now contain both the ship and the implicitly-added shipping-line counterparties.
	_, shipCp := order.GetCounterpartyByRoleAndContactID(dbo4logist.CounterpartyRoleShip, "ship1")
	assert.NotNil(t, shipCp)
	_, lineCp := order.GetCounterpartyByRoleAndContactID(dbo4logist.CounterpartyRoleShippingLine, "shipline1")
	assert.NotNil(t, lineCp, "the parent shipping-line counterparty must be added to the order")
}

func TestDeleteOrderCounterpartyTxWorker_PickPointRemovesCounterparty(t *testing.T) {
	order := mocks4logist.ValidOrderDto1(t)
	params := newCounterpartyParams(t, order, []string{"u1"})

	beforeCp := len(order.Counterparties)

	// Port2dock2 is a pick_point counterparty. Its role is neither dispatch_point nor dispatcher,
	// so the shipping-point deletion branches are skipped (avoiding nil Location dereference),
	// exercising deleteCounterpartyAndChildren's removal path.
	err := deleteOrderCounterpartyTxWorker(params, dto4logist.DeleteOrderCounterpartyRequest{
		Role:      dbo4logist.CounterpartyRolePickPoint,
		ContactID: mocks4logist.Port2dock2ContactID,
	})
	assert.NoError(t, err)
	assert.True(t, params.Changed.Counterparties)

	_, cp := order.GetCounterpartyByRoleAndContactID(dbo4logist.CounterpartyRolePickPoint, mocks4logist.Port2dock2ContactID)
	assert.Nil(t, cp, "the pick_point counterparty must be removed")
	assert.Less(t, len(order.Counterparties), beforeCp)
}

func TestDeleteOrderCounterpartyTxWorker_Dispatcher(t *testing.T) {
	order := mocks4logist.ValidOrderDto1(t)
	params := newCounterpartyParams(t, order, []string{"u1"})

	beforeSp := len(order.ShippingPoints)
	beforeCp := len(order.ContainerPoints)

	// Dispatcher2 is the counterparty of ShippingPoint3WithoutContainersID.
	err := deleteOrderCounterpartyTxWorker(params, dto4logist.DeleteOrderCounterpartyRequest{
		Role:      dbo4logist.CounterpartyRoleDispatcher,
		ContactID: mocks4logist.Dispatcher2ContactID,
	})
	assert.NoError(t, err)

	// The shipping point whose Counterparty.ContactID == Dispatcher2 must be removed.
	assert.True(t, params.Changed.ShippingPoints)
	assert.Less(t, len(order.ShippingPoints), beforeSp)
	for _, sp := range order.ShippingPoints {
		assert.NotEqual(t, mocks4logist.Dispatcher2ContactID, sp.Counterparty.ContactID)
	}
	// Container points should be unchanged because the removed shipping point had no containers.
	assert.Equal(t, beforeCp, len(order.ContainerPoints))
}

func TestDeleteOrderCounterpartyTxWorker_TruckerRemovesSegment(t *testing.T) {
	order := mocks4logist.ValidOrderDto1(t)
	// Add a trucker counterparty and a segment driven by it.
	order.Contacts = append(order.Contacts, &dbo4logist.OrderContact{
		ID: mocks4logist.Trucker1ContactID, Type: "company", Title: "Trucker 1", CountryID: "IE",
	})
	order.Counterparties = append(order.Counterparties, &dbo4logist.OrderCounterparty{
		ContactID: mocks4logist.Trucker1ContactID, Role: dbo4logist.CounterpartyRoleTrucker,
		Title: "Trucker 1", CountryID: "IE",
	})
	order.Segments = append(order.Segments, &dbo4logist.ContainerSegment{
		ByContactID: mocks4logist.Trucker1ContactID,
		ContainerSegmentKey: dbo4logist.ContainerSegmentKey{
			ContainerID: mocks4logist.Container3ID,
			From:        dbo4logist.SegmentEndpoint{ShippingPointID: mocks4logist.ShippingPoint3WithoutContainersID},
			To:          dbo4logist.SegmentEndpoint{ShippingPointID: mocks4logist.ShippingPoint2With2ContainersID},
		},
	})
	params := newCounterpartyParams(t, order, []string{"u1"})

	beforeSeg := len(order.Segments)
	err := deleteOrderCounterpartyTxWorker(params, dto4logist.DeleteOrderCounterpartyRequest{
		Role:      dbo4logist.CounterpartyRoleTrucker,
		ContactID: mocks4logist.Trucker1ContactID,
	})
	assert.NoError(t, err)
	assert.True(t, params.Changed.Segments)
	assert.Less(t, len(order.Segments), beforeSeg)
	for _, seg := range order.Segments {
		assert.NotEqual(t, mocks4logist.Trucker1ContactID, seg.ByContactID)
	}
}

func TestDeleteCounterpartyAndChildren_PanicsOnInvalidInput(t *testing.T) {
	order := mocks4logist.ValidEmptyOrder(t)
	params := newCounterpartyParams(t, order, []string{"u1"})
	assert.Panics(t, func() {
		deleteCounterpartyAndChildren(params, "not_a_real_role", "c1")
	}, "invalid role must panic")
	assert.Panics(t, func() {
		deleteCounterpartyAndChildren(params, dbo4logist.CounterpartyRoleDispatcher, "  ")
	}, "empty contactID must panic")
}

func TestSetOrderCounterpartyTxWorker_RefNumberUpdateOnExisting(t *testing.T) {
	order := mocks4logist.ValidOrderDto1(t)
	params := newCounterpartyParams(t, order, []string{"u1"})
	tx := mocks4logist.MockTx(t)
	tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()

	// Dispatcher1 already exists as a counterparty in ValidOrderDto1: setting a RefNumber updates it
	// and the worker returns no newly-created counterparties.
	result, err := setOrderCounterpartyTxWorker(context.Background(), "u1", tx, params,
		dto4logist.SetOrderCounterpartiesRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Counterparties: []dto4logist.SetOrderCounterparty{
				{ContactID: mocks4logist.Dispatcher1ContactID, Role: dbo4logist.CounterpartyRoleDispatcher, RefNumber: " REF-1 "},
			},
		})
	assert.NoError(t, err)
	assert.Empty(t, result, "updating an existing counterparty creates no new counterparty")

	_, cp := order.GetCounterpartyByRoleAndContactID(dbo4logist.CounterpartyRoleDispatcher, mocks4logist.Dispatcher1ContactID)
	assert.NotNil(t, cp)
	assert.Equal(t, "REF-1", cp.RefNumber)
}

func TestSetOrderCounterpartyTxWorker_DuplicateContactID(t *testing.T) {
	order := mocks4logist.ValidOrderDto1(t)
	params := newCounterpartyParams(t, order, []string{"u1"})
	tx := mocks4logist.MockTx(t)
	tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()

	_, err := setOrderCounterpartyTxWorker(context.Background(), "u1", tx, params,
		dto4logist.SetOrderCounterpartiesRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Counterparties: []dto4logist.SetOrderCounterparty{
				{ContactID: mocks4logist.Dispatcher1ContactID, Role: dbo4logist.CounterpartyRoleDispatcher},
				{ContactID: mocks4logist.Dispatcher1ContactID, Role: dbo4logist.CounterpartyRoleDispatcher},
			},
		})
	assert.NoError(t, err)
}

func TestSetOrderCounterpartyTxWorker_GetMultiFails(t *testing.T) {
	order := mocks4logist.ValidOrderDto1(t)
	params := newCounterpartyParams(t, order, []string{"u1"})
	mockCtrl := gomock.NewController(t)
	tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
	tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).Return(errors.New("db fail"))

	_, err := setOrderCounterpartyTxWorker(context.Background(), "u1", tx, params,
		dto4logist.SetOrderCounterpartiesRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Counterparties: []dto4logist.SetOrderCounterparty{
				{ContactID: "c1", Role: dbo4logist.CounterpartyRoleBuyer},
			},
		})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get order or contact records")
}

func TestSetOrderCounterpartyTxWorker_ShipRoleEmptyCountry(t *testing.T) {
	order := mocks4logist.ValidEmptyOrder(t)
	order.SpaceID = "space1"
	order.Contacts = []*dbo4logist.OrderContact{
		{ID: "p1", Type: "company", Title: "Parent Shipping Line", CountryID: "IE"},
	}
	order.Counterparties = []*dbo4logist.OrderCounterparty{
		{Role: dbo4logist.CounterpartyRoleShippingLine, ContactID: "p1", CountryID: "IE", Title: "Parent Shipping Line"},
	}
	params := newCounterpartyParams(t, order, []string{"u1"})
	mockCtrl := gomock.NewController(t)
	tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
	tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, records []dalrecord.Record) error {
		for _, r := range records {
			if r.Key().Collection() == dbo4contactus.SpaceContactsCollection {
				c := r.Data().(*dbo4contactus.ContactDbo)
				c.Type = "company"
				c.Title = "Ship 1"
				c.ParentID = "p1"
				c.CountryID = ""
			}
		}
		return nil
	})

	res, err := setOrderCounterpartyTxWorker(context.Background(), "u1", tx, params,
		dto4logist.SetOrderCounterpartiesRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Counterparties: []dto4logist.SetOrderCounterparty{
				{ContactID: "ship1", Role: dbo4logist.CounterpartyRoleShip},
			},
		})
	assert.NoError(t, err)
	assert.Len(t, res, 1)
	_, contact := order.GetContactByID("ship1")
	require.NotNil(t, contact)
	assert.Equal(t, with.UnknownCountryID, contact.CountryID)
}

func TestSetOrderCounterpartyTxWorker_ReplaceCounterpartyAndRemoveOldContact(t *testing.T) {
	order := mocks4logist.ValidEmptyOrder(t)
	order.Contacts = []*dbo4logist.OrderContact{
		{ID: "c_old", Type: "company", Title: "Old Buyer", CountryID: "IE"},
	}
	order.Counterparties = []*dbo4logist.OrderCounterparty{
		{ContactID: "c_old", Role: dbo4logist.CounterpartyRoleBuyer, Title: "Old Buyer", CountryID: "IE", RefNumber: "OLD_REF"},
	}
	params := newCounterpartyParams(t, order, []string{"u1"})

	mockCtrl := gomock.NewController(t)
	tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
	tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, records []dalrecord.Record) error {
		for _, r := range records {
			if r.Key().Collection() == dbo4contactus.SpaceContactsCollection {
				c := r.Data().(*dbo4contactus.ContactDbo)
				c.Type = "company"
				c.Title = "New Buyer"
				c.CountryID = "IE"
			}
		}
		return nil
	})

	res, err := setOrderCounterpartyTxWorker(context.Background(), "u1", tx, params,
		dto4logist.SetOrderCounterpartiesRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Counterparties: []dto4logist.SetOrderCounterparty{
				{ContactID: "c_new", Role: dbo4logist.CounterpartyRoleBuyer, RefNumber: "NEW_REF"},
			},
		})
	assert.NoError(t, err)
	assert.Len(t, res, 1)
	assert.Equal(t, 1, len(order.Counterparties))
	assert.Equal(t, "c_new", order.Counterparties[0].ContactID)
	// c_old should be removed from Contacts
	assert.Equal(t, 1, len(order.Contacts))
	assert.Equal(t, "c_new", order.Contacts[0].ID)
}

func TestSetOrderCounterpartyTxWorker_OrderInvalidBeforeSave(t *testing.T) {
	order := mocks4logist.ValidEmptyOrder(t)
	order.Status = "" // invalid order status
	params := newCounterpartyParams(t, order, []string{"u1"})

	mockCtrl := gomock.NewController(t)
	tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
	tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, records []dalrecord.Record) error {
		for _, r := range records {
			if r.Key().Collection() == dbo4contactus.SpaceContactsCollection {
				c := r.Data().(*dbo4contactus.ContactDbo)
				c.Type = "company"
				c.Title = "Buyer"
				c.CountryID = "IE"
			}
		}
		return nil
	})

	_, err := setOrderCounterpartyTxWorker(context.Background(), "u1", tx, params,
		dto4logist.SetOrderCounterpartiesRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Counterparties: []dto4logist.SetOrderCounterparty{
				{ContactID: "c1", Role: dbo4logist.CounterpartyRoleBuyer},
			},
		})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "order record is not valid")
}

func TestSetOrderCounterpartyParent_ErrorsAndShortCircuits(t *testing.T) {
	ctx := context.Background()
	orderDto := mocks4logist.ValidEmptyOrder(t)
	orderDto.SpaceID = "space1"
	orderDto.SpaceIDs = []coretypes.SpaceID{"space1"}
	order := dbo4logist.Order{Dto: orderDto}

	t.Run("unsupported_child_role", func(t *testing.T) {
		err := setOrderCounterpartyParent(ctx, nil, order, "p1", &dbo4logist.OrderCounterparty{
			Role: dbo4logist.CounterpartyRoleTrucker,
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unsupported child counterparty role")
	})

	t.Run("parent_already_exists", func(t *testing.T) {
		order.Dto.Counterparties = []*dbo4logist.OrderCounterparty{
			{Role: dbo4logist.CounterpartyRoleShippingLine, ContactID: "p1"},
		}
		err := setOrderCounterpartyParent(ctx, nil, order, "p1", &dbo4logist.OrderCounterparty{
			Role: dbo4logist.CounterpartyRoleShip,
		})
		assert.NoError(t, err)
	})

	t.Run("parent_get_fails", func(t *testing.T) {
		order.Dto.Counterparties = nil
		order.Dto.Contacts = nil
		mockCtrl := gomock.NewController(t)
		tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
		tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db parent get error"))

		err := setOrderCounterpartyParent(ctx, tx, order, "p1", &dbo4logist.OrderCounterparty{
			Role: dbo4logist.CounterpartyRoleShip,
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to get parent contact record")
	})
}

func TestSetOrderCounterpartyTxWorker_UnsupportedChildRole(t *testing.T) {
	order := mocks4logist.ValidEmptyOrder(t)
	params := newCounterpartyParams(t, order, []string{"u1"})
	mockCtrl := gomock.NewController(t)
	tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
	tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, records []dalrecord.Record) error {
		for _, r := range records {
			if r.Key().Collection() == dbo4contactus.SpaceContactsCollection {
				c := r.Data().(*dbo4contactus.ContactDbo)
				c.Type = "company"
				c.Title = "Trucker 1"
				c.ParentID = "p1"
				c.CountryID = "IE"
			}
		}
		return nil
	})

	_, err := setOrderCounterpartyTxWorker(context.Background(), "u1", tx, params,
		dto4logist.SetOrderCounterpartiesRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Counterparties: []dto4logist.SetOrderCounterparty{
				{ContactID: "c1", Role: dbo4logist.CounterpartyRoleTrucker},
			},
		})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported child counterparty role")
}

func TestSetOrderCounterpartyTxWorker_SetParentError(t *testing.T) {
	order := mocks4logist.ValidEmptyOrder(t)
	params := newCounterpartyParams(t, order, []string{"u1"})
	mockCtrl := gomock.NewController(t)
	tx := mock_dal.NewMockReadwriteTransaction(mockCtrl)
	tx.EXPECT().GetMulti(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, records []dalrecord.Record) error {
		for _, r := range records {
			if r.Key().Collection() == dbo4contactus.SpaceContactsCollection {
				c := r.Data().(*dbo4contactus.ContactDbo)
				c.Type = "company"
				c.Title = "Ship 1"
				c.ParentID = "p1"
				c.CountryID = "IE"
			}
		}
		return nil
	})
	tx.EXPECT().Get(gomock.Any(), gomock.Any()).Return(errors.New("db parent get error"))

	_, err := setOrderCounterpartyTxWorker(context.Background(), "u1", tx, params,
		dto4logist.SetOrderCounterpartiesRequest{
			OrderRequest: dto4logist.NewOrderRequest("space1", "order1"),
			Counterparties: []dto4logist.SetOrderCounterparty{
				{ContactID: "c1", Role: dbo4logist.CounterpartyRoleShip},
			},
		})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to get parent contact record")
}
