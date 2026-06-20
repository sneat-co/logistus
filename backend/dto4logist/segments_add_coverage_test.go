package dto4logist

import (
	"testing"

	"github.com/sneat-co/logistus/backend/dbo4logist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func validSegmentContainerData() SegmentContainerData {
	return SegmentContainerData{ID: "c1"}
}

func TestSegmentContainerData_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, validSegmentContainerData().Validate())
	})
	t.Run("missing_id", func(t *testing.T) {
		v := SegmentContainerData{}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "id")
	})
	t.Run("invalid_to_load", func(t *testing.T) {
		v := SegmentContainerData{ID: "c1"}
		v.ToLoad = &dbo4logist.FreightLoad{NumberOfPallets: -1}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "toPick")
	})
	t.Run("invalid_to_unload", func(t *testing.T) {
		v := SegmentContainerData{ID: "c1"}
		v.ToUnload = &dbo4logist.FreightLoad{NumberOfPallets: -1}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "toDrop")
	})
}

func validAddSegmentParty() AddSegmentParty {
	return AddSegmentParty{
		Counterparty: dbo4logist.SegmentCounterparty{
			ContactID: "contact1",
			Role:      dbo4logist.CounterpartyRoleTrucker,
		},
	}
}

func TestAddSegmentParty_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, validAddSegmentParty().Validate())
	})
	t.Run("invalid_counterparty", func(t *testing.T) {
		v := AddSegmentParty{}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "counterparty")
	})
	t.Run("untrimmed_ref_number", func(t *testing.T) {
		v := validAddSegmentParty()
		v.RefNumber = " ref "
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "refNumber")
	})
}

func validAddSegmentEndpoint() AddSegmentEndpoint {
	return AddSegmentEndpoint{AddSegmentParty: validAddSegmentParty()}
}

func TestAddSegmentEndpoint_Validate(t *testing.T) {
	t.Run("valid_no_date", func(t *testing.T) {
		assert.NoError(t, validAddSegmentEndpoint().Validate())
	})
	t.Run("valid_with_date", func(t *testing.T) {
		v := validAddSegmentEndpoint()
		v.Date = "2020-01-02"
		assert.NoError(t, v.Validate())
	})
	t.Run("invalid_party", func(t *testing.T) {
		v := AddSegmentEndpoint{}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "AddSegmentParty")
	})
	t.Run("invalid_date", func(t *testing.T) {
		v := validAddSegmentEndpoint()
		v.Date = "bad-date"
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "date")
	})
}

func validAddSegmentsRequest() AddSegmentsRequest {
	return AddSegmentsRequest{
		OrderRequest: validOrderRequest(),
		From:         validAddSegmentEndpoint(),
		To:           validAddSegmentEndpoint(),
		Containers:   []SegmentContainerData{validSegmentContainerData()},
	}
}

func TestAddSegmentsRequest_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		assert.NoError(t, validAddSegmentsRequest().Validate())
	})
	t.Run("invalid_from", func(t *testing.T) {
		v := validAddSegmentsRequest()
		v.From = AddSegmentEndpoint{}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "from")
	})
	t.Run("invalid_to", func(t *testing.T) {
		v := validAddSegmentsRequest()
		v.To = AddSegmentEndpoint{}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "to")
	})
	t.Run("valid_with_by_trucker", func(t *testing.T) {
		v := validAddSegmentsRequest()
		by := validAddSegmentParty()
		v.By = &by
		assert.NoError(t, v.Validate())
	})
	t.Run("invalid_by", func(t *testing.T) {
		v := validAddSegmentsRequest()
		v.By = &AddSegmentParty{}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "by")
	})
	t.Run("by_wrong_role", func(t *testing.T) {
		v := validAddSegmentsRequest()
		by := AddSegmentParty{Counterparty: dbo4logist.SegmentCounterparty{
			ContactID: "contact1",
			Role:      dbo4logist.CounterpartyRolePickPoint,
		}}
		v.By = &by
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "by.counterparty.role")
	})
	t.Run("no_containers", func(t *testing.T) {
		v := validAddSegmentsRequest()
		v.Containers = nil
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "containers")
	})
	t.Run("invalid_container", func(t *testing.T) {
		v := validAddSegmentsRequest()
		v.Containers = []SegmentContainerData{{ID: ""}}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "containers[0]")
	})
	t.Run("duplicate_container_ids", func(t *testing.T) {
		v := validAddSegmentsRequest()
		v.Containers = []SegmentContainerData{{ID: "dup"}, {ID: "dup"}}
		err := v.Validate()
		require.Error(t, err)
		assert.ErrorContains(t, err, "duplicate")
	})
}
