package facade4logist

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dal-go/dalgo/dal"
	dalrecord "github.com/dal-go/record"
	"github.com/dal-go/record/update"
	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/sneat-co/logistus/backend/dto4logist"
	"github.com/sneat-co/logistus/backend/mocks4logist"
	"github.com/sneat-co/sneat-core-modules/spaceus/dal4spaceus"
	"github.com/sneat-co/sneat-core-modules/spaceus/dto4spaceus"
	"github.com/sneat-co/sneat-go-core/coretypes"
	"github.com/sneat-co/sneat-go-core/facade"
	"github.com/sneat-co/sneat-go-core/sneatcoretesting"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func seedValidOrder(ctx context.Context, t *testing.T, tx dal.ReadwriteTransaction, orderID string) *dbo4logist.OrderDbo {
	t.Helper()
	order := dbo4logist.NewOrder(txTestSpaceID, orderID)
	orderDto := mocks4logist.ValidOrderDto1(t)
	orderDto.SpaceID = txTestSpaceID
	orderDto.SpaceIDs = []coretypes.SpaceID{txTestSpaceID}
	orderDto.CreatedAt = time.Now()
	orderDto.CreatedBy = "u1"
	*order.Dto = *orderDto
	require.NoError(t, tx.Insert(ctx, order.Record))
	return order.Dto
}

func setupSpaceWorkerMock(db dal.DB) func() {
	orig := dal4spaceus.RunSpaceWorkerWithUserContext
	dal4spaceus.RunSpaceWorkerWithUserContext = func(ctx facade.ContextWithUser, spaceID coretypes.SpaceID, worker func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4spaceus.SpaceWorkerParams) error) error {
		return db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			ctxWithUser := facade.NewContextWithUser(txCtx, ctx.User())
			return worker(ctxWithUser, tx, newSpaceParams())
		})
	}
	return func() { dal4spaceus.RunSpaceWorkerWithUserContext = orig }
}

func TestRunOrderWorker_InvalidRequest(t *testing.T) {
	ctx := facade.NewContextWithUserID(context.Background(), "u1")
	err := RunOrderWorker(ctx, dto4logist.OrderRequest{}, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, _ *OrderWorkerParams) error {
		return nil
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "invalid order request")
}

func TestRunOrderWorker_GetFails(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	defer setupSpaceWorkerMock(db)()

	ctx := facade.NewContextWithUserID(context.Background(), "u1")
	req := dto4logist.OrderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: txTestSpaceID},
		OrderID:      "non-existent-order",
	}
	err := RunOrderWorker(ctx, req, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, _ *OrderWorkerParams) error {
		return nil
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to load order record")
}

type corruptOrderOnGetTx struct {
	dal.ReadwriteTransaction
}

func (c *corruptOrderOnGetTx) Get(ctx context.Context, record dalrecord.Record) error {
	if err := c.ReadwriteTransaction.Get(ctx, record); err != nil {
		return err
	}
	if dto, ok := record.Data().(*dbo4logist.OrderDbo); ok {
		dto.Status = "" // Corrupt status so Validate() fails
	}
	return nil
}

func TestRunOrderWorker_LoadedOrderInvalid(t *testing.T) {
	orig := dal4spaceus.RunSpaceWorkerWithUserContext
	defer func() { dal4spaceus.RunSpaceWorkerWithUserContext = orig }()

	db := sneatcoretesting.NewMemoryDB()
	ctx := facade.NewContextWithUserID(context.Background(), "u1")
	err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		seedValidOrder(txCtx, t, tx, "bad-order")
		return nil
	})
	require.NoError(t, err)

	dal4spaceus.RunSpaceWorkerWithUserContext = func(ctx facade.ContextWithUser, spaceID coretypes.SpaceID, worker func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4spaceus.SpaceWorkerParams) error) error {
		return db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			corruptTx := &corruptOrderOnGetTx{ReadwriteTransaction: tx}
			ctxWithUser := facade.NewContextWithUser(txCtx, ctx.User())
			return worker(ctxWithUser, corruptTx, newSpaceParams())
		})
	}

	req := dto4logist.OrderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: txTestSpaceID},
		OrderID:      "bad-order",
	}
	err = RunOrderWorker(ctx, req, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, _ *OrderWorkerParams) error {
		return nil
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "loaded order is not valid")
}

func TestRunOrderWorker_WorkerFails(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	defer setupSpaceWorkerMock(db)()

	ctx := facade.NewContextWithUserID(context.Background(), "u1")
	err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		seedValidOrder(txCtx, t, tx, "ord-1")
		return nil
	})
	require.NoError(t, err)

	req := dto4logist.OrderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: txTestSpaceID},
		OrderID:      "ord-1",
	}
	err = RunOrderWorker(ctx, req, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, _ *OrderWorkerParams) error {
		return errors.New("boom in worker")
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed in order worker: boom in worker")
}

func TestRunOrderWorker_NoUpdates(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	defer setupSpaceWorkerMock(db)()

	ctx := facade.NewContextWithUserID(context.Background(), "u1")
	err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		seedValidOrder(txCtx, t, tx, "ord-1")
		return nil
	})
	require.NoError(t, err)

	req := dto4logist.OrderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: txTestSpaceID},
		OrderID:      "ord-1",
	}
	err = RunOrderWorker(ctx, req, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, _ *OrderWorkerParams) error {
		// No changes recorded in params.Changed
		return nil
	})
	require.NoError(t, err)
}

func TestRunOrderWorker_AllChangesApplied(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	defer setupSpaceWorkerMock(db)()

	ctx := facade.NewContextWithUserID(context.Background(), "u1")
	err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		seedValidOrder(txCtx, t, tx, "ord-1")
		return nil
	})
	require.NoError(t, err)

	req := dto4logist.OrderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: txTestSpaceID},
		OrderID:      "ord-1",
	}
	err = RunOrderWorker(ctx, req, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, params *OrderWorkerParams) error {
		params.Changed.Status = true
		params.Order.Dto.Status = dbo4logist.OrderStatusActive
		params.Changed.ContainerPoints = true
		params.Changed.Counterparties = true
		params.Changed.Contacts = true
		params.Changed.ShippingPoints = true
		params.Changed.Containers = true
		params.Changed.Segments = true
		return nil
	})
	require.NoError(t, err)
}

func TestRunOrderWorker_InvalidBeforePreparingUpdates(t *testing.T) {
	db := sneatcoretesting.NewMemoryDB()
	defer setupSpaceWorkerMock(db)()

	ctx := facade.NewContextWithUserID(context.Background(), "u1")
	err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		seedValidOrder(txCtx, t, tx, "ord-1")
		return nil
	})
	require.NoError(t, err)

	req := dto4logist.OrderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: txTestSpaceID},
		OrderID:      "ord-1",
	}
	err = RunOrderWorker(ctx, req, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, params *OrderWorkerParams) error {
		params.Changed.Status = true
		// Corrupt order to make Validate() fail before updates
		params.Order.Dto.Status = ""
		return nil
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "order is not valid before pushing updates to DB")
}

func TestRunOrderWorker_UpdateFails(t *testing.T) {
	orig := dal4spaceus.RunSpaceWorkerWithUserContext
	defer func() { dal4spaceus.RunSpaceWorkerWithUserContext = orig }()

	db := sneatcoretesting.NewMemoryDB()
	ctx := facade.NewContextWithUserID(context.Background(), "u1")
	err := db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
		seedValidOrder(txCtx, t, tx, "ord-1")
		return nil
	})
	require.NoError(t, err)

	dal4spaceus.RunSpaceWorkerWithUserContext = func(ctx facade.ContextWithUser, spaceID coretypes.SpaceID, worker func(ctx facade.ContextWithUser, tx dal.ReadwriteTransaction, params *dal4spaceus.SpaceWorkerParams) error) error {
		return db.RunReadwriteTransaction(ctx, func(txCtx context.Context, tx dal.ReadwriteTransaction) error {
			failTx := &failingUpdateTx{ReadwriteTransaction: tx}
			ctxWithUser := facade.NewContextWithUser(txCtx, ctx.User())
			return worker(ctxWithUser, failTx, newSpaceParams())
		})
	}

	req := dto4logist.OrderRequest{
		SpaceRequest: dto4spaceus.SpaceRequest{SpaceID: txTestSpaceID},
		OrderID:      "ord-1",
	}
	err = RunOrderWorker(ctx, req, func(_ facade.ContextWithUser, _ dal.ReadwriteTransaction, params *OrderWorkerParams) error {
		params.Changed.Status = true
		return nil
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to update order record")
}

type failingUpdateTx struct {
	dal.ReadwriteTransaction
}

func (f *failingUpdateTx) Update(ctx context.Context, key *dalrecord.Key, updates []update.Update, preconditions ...dal.Precondition) error {
	return errors.New("update simulated failure")
}
