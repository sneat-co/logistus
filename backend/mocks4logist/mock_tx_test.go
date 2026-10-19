package mocks4logist

import (
	"context"
	"testing"

	"github.com/dal-go/record"
	"github.com/sneat-co/contactus/backend/dal4contactus"
	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const mockTxSpaceID coretypes.SpaceID = "space1"

// TestMockTx_GetOrder verifies that Get on an order record marks it active (as production code expects).
func TestMockTx_GetOrder(t *testing.T) {
	ctx := context.Background()
	tx := MockTx(t)

	order := dbo4logist.NewOrder(mockTxSpaceID, "order1")
	require.NoError(t, tx.Get(ctx, order.Record))
	assert.Equal(t, dbo4logist.OrderStatus("active"), order.Dto.Status)
}

// TestMockTx_GetKnownContacts loads every contact ID the mock knows about and asserts the
// company/location metadata and parent linkage it fills in.
func TestMockTx_GetKnownContacts(t *testing.T) {
	ctx := context.Background()
	tx := MockTx(t)

	companies := []string{
		Dispatcher1ContactID,
		Dispatcher2ContactID,
		Port1ContactID,
		Port2ContactID,
		Trucker1ContactID,
	}
	for _, contactID := range companies {
		contact := dal4contactus.NewContactEntry(mockTxSpaceID, contactID)
		require.NoErrorf(t, tx.Get(ctx, contact.Record), "contactID=%s", contactID)
		assert.Equalf(t, "company", string(contact.Data.Type), "contactID=%s", contactID)
		assert.NotEmptyf(t, contact.Data.Title, "contactID=%s", contactID)
		assert.Equal(t, "IE", contact.Data.CountryID)
	}

	locations := map[string]string{
		Dispatcher1warehouse1ContactID: Dispatcher1ContactID,
		Dispatcher2warehouse1ContactID: Dispatcher2ContactID,
		Dispatcher2warehouse2ContactID: Dispatcher2ContactID,
		Port1dock1ContactID:            Port1ContactID,
		Port2dock1ContactID:            Port2ContactID,
		Port2dock2ContactID:            Port2ContactID,
	}
	for contactID, parentID := range locations {
		contact := dal4contactus.NewContactEntry(mockTxSpaceID, contactID)
		require.NoErrorf(t, tx.Get(ctx, contact.Record), "contactID=%s", contactID)
		assert.Equalf(t, "location", string(contact.Data.Type), "contactID=%s", contactID)
		assert.Equalf(t, parentID, contact.Data.ParentID, "contactID=%s", contactID)
		require.NotNilf(t, contact.Data.Address, "contactID=%s", contactID)
		assert.Equalf(t, "IE", contact.Data.Address.CountryID, "contactID=%s", contactID)
	}

	specialCases := []string{
		LocationWithoutParentContactID,
		LocationWithMissingParentContactID,
		LocationWithInvalidParentContactID,
		InvalidContactID,
	}
	for _, contactID := range specialCases {
		contact := dal4contactus.NewContactEntry(mockTxSpaceID, contactID)
		require.NoErrorf(t, tx.Get(ctx, contact.Record), "contactID=%s", contactID)
	}
}

// TestMockTx_GetUnknownContactReturnsNotFound verifies the default branch returns a not-found error.
func TestMockTx_GetUnknownContactReturnsNotFound(t *testing.T) {
	ctx := context.Background()
	tx := MockTx(t)

	contact := dal4contactus.NewContactEntry(mockTxSpaceID, "nosuchcontact")
	err := tx.Get(ctx, contact.Record)
	require.Error(t, err)
	assert.True(t, record.IsNotFound(err), "expected a not-found error, got: %v", err)
}

type fakeReporter struct {
	fatalCalled bool
}

func (r *fakeReporter) Errorf(format string, args ...any) {}

func (r *fakeReporter) Fatalf(format string, args ...any) {
	r.fatalCalled = true
}

// TestMockTx_UnexpectedCollection verifies default collection calls t.Fatalf.
func TestMockTx_UnexpectedCollection(t *testing.T) {
	ctx := context.Background()
	reporter := &fakeReporter{}
	tx := MockTx(reporter)

	rec := record.NewRecordWithData(record.NewKeyWithID("unknown_collection", "id1"), map[string]any{})
	_ = tx.Get(ctx, rec)
	assert.True(t, reporter.fatalCalled, "expected Fatalf on unknown collection")
}
