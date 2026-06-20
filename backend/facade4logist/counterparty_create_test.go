package facade4logist

import (
	"testing"

	"github.com/sneat-co/logistus/backend/dto4logist"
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
