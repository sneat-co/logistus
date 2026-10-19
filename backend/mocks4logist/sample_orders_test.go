package mocks4logist

import (
	"testing"

	"github.com/sneat-co/logistus/backend/dbo4logist"
)

const (
	orderMustBeValid = "this test order must be valid, got unexpected error: %v"
)

func TestValidEmptyOrder(t *testing.T) {
	order := ValidEmptyOrder(t)
	if err := order.Validate(); err != nil {
		t.Errorf(orderMustBeValid, err)
	}
}

func TestValidOrderWith3UnassignedContainers(t *testing.T) {
	order := ValidOrderWith3UnassignedContainers(t)
	if err := order.Validate(); err != nil {
		t.Errorf(orderMustBeValid, err)
	}
}

func TestValidOrderWith4containers2points1port(t *testing.T) {
	order := ValidOrderDto1(t)
	if err := order.Validate(); err != nil {
		t.Errorf(orderMustBeValid, err)
	}
}

type fakeTB struct {
	testing.TB
	failed bool
}

func (f *fakeTB) Errorf(format string, args ...any) {
	f.failed = true
}

func TestAssertOrderValid(t *testing.T) {
	fake := &fakeTB{}
	assertOrderValid(fake, ValidEmptyOrder(t))
	if fake.failed {
		t.Errorf("expected ValidEmptyOrder to pass assertOrderValid")
	}

	fake = &fakeTB{}
	assertOrderValid(fake, &dbo4logist.OrderDbo{})
	if !fake.failed {
		t.Errorf("expected empty order to fail assertOrderValid")
	}
}
