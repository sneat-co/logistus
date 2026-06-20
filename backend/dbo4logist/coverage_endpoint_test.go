package dbo4logist

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContainerEndpoint_IsEmpty_Cov(t *testing.T) {
	assert.True(t, ContainerEndpoint{}.IsEmpty())
	assert.False(t, ContainerEndpoint{ScheduledDate: "2023-01-01"}.IsEmpty())
	assert.False(t, ContainerEndpoint{ActualDate: "2023-01-01"}.IsEmpty())
	assert.False(t, ContainerEndpoint{ByContactID: "c1"}.IsEmpty())
}

func TestContainerEndpoint_String_Cov(t *testing.T) {
	s := ContainerEndpoint{ByContactID: "c1", ScheduledDate: "2023-01-01", ActualDate: "2023-01-02"}.String()
	assert.Contains(t, s, "c1")
	assert.Contains(t, s, "2023-01-01")
	assert.Contains(t, s, "2023-01-02")
}

func TestContainerEndpoint_Validate_Cov(t *testing.T) {
	tests := []struct {
		name    string
		v       ContainerEndpoint
		wantErr bool
	}{
		{"empty", ContainerEndpoint{}, false},
		{"valid_dates", ContainerEndpoint{ScheduledDate: "2023-01-01", ActualDate: "2023-01-02"}, false},
		{"bad_scheduled", ContainerEndpoint{ScheduledDate: "not-a-date"}, true},
		{"bad_actual", ContainerEndpoint{ActualDate: "not-a-date"}, true},
		{"untrimmed_contact", ContainerEndpoint{ByContactID: " c1 "}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.v.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestContainerEndpoints_Validate_Cov(t *testing.T) {
	tests := []struct {
		name    string
		v       ContainerEndpoints
		wantErr bool
	}{
		{"both_nil", ContainerEndpoints{}, false},
		{"valid_both", ContainerEndpoints{
			Arrival:   &ContainerEndpoint{ScheduledDate: "2023-01-01"},
			Departure: &ContainerEndpoint{ScheduledDate: "2023-01-02"},
		}, false},
		{"bad_arrival", ContainerEndpoints{Arrival: &ContainerEndpoint{ScheduledDate: "bad"}}, true},
		{"bad_departure", ContainerEndpoints{Departure: &ContainerEndpoint{ScheduledDate: "bad"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.v.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestContainerEndpoints_Strings_Cov(t *testing.T) {
	s := ContainerEndpoints{
		Arrival:   &ContainerEndpoint{ScheduledDate: "2023-01-01"},
		Departure: &ContainerEndpoint{ScheduledDate: "2023-01-02"},
	}.Strings()
	assert.Contains(t, s, "ContainerEndpoints")
}
