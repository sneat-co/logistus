package dbo4logist

import (
	"testing"

	"github.com/sneat-co/sneat-ext-contracts/contactus/contactusmodels/briefs4contactus"
	"github.com/stretchr/testify/assert"
)

func validOrderContact(id, parentID string) *OrderContact {
	return &OrderContact{ID: id, Type: briefs4contactus.ContactTypeCompany, Title: "Title " + id, ParentID: parentID, CountryID: "US"}
}

func TestOrderContact_String_Cov(t *testing.T) {
	s := validOrderContact("c1", "p1").String()
	assert.Contains(t, s, "c1")
	assert.Contains(t, s, "p1")
}

func TestOrderContact_Validate_Cov(t *testing.T) {
	tests := []struct {
		name    string
		v       OrderContact
		wantErr bool
	}{
		{"valid", OrderContact{ID: "c1", Type: briefs4contactus.ContactTypeCompany, Title: "T", CountryID: "US"}, false},
		{"valid_country", OrderContact{ID: "c1", Type: briefs4contactus.ContactTypePerson, Title: "T", CountryID: "GB"}, false},
		{"missing_country", OrderContact{ID: "c1", Type: briefs4contactus.ContactTypeCompany, Title: "T"}, true},
		{"missing_id", OrderContact{Type: briefs4contactus.ContactTypeCompany, Title: "T", CountryID: "US"}, true},
		{"bad_type", OrderContact{ID: "c1", Type: "bad", Title: "T", CountryID: "US"}, true},
		{"parent_equals_id", OrderContact{ID: "c1", ParentID: "c1", Type: briefs4contactus.ContactTypeCompany, Title: "T", CountryID: "US"}, true},
		{"missing_title", OrderContact{ID: "c1", Type: briefs4contactus.ContactTypeCompany, CountryID: "US"}, true},
		{"bad_country", OrderContact{ID: "c1", Type: briefs4contactus.ContactTypeCompany, Title: "T", CountryID: "USA"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.wantErr {
				assert.Error(t, tt.v.Validate())
			} else {
				assert.NoError(t, tt.v.Validate())
			}
		})
	}
}

func TestWithOrderContacts_Validate_Cov(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		v := WithOrderContacts{Contacts: []*OrderContact{
			validOrderContact("p1", ""),
			validOrderContact("c1", "p1"),
		}}
		assert.NoError(t, v.Validate())
	})
	t.Run("empty", func(t *testing.T) {
		assert.Error(t, WithOrderContacts{}.Validate())
	})
	t.Run("invalid_contact", func(t *testing.T) {
		v := WithOrderContacts{Contacts: []*OrderContact{{ID: "c1", Type: "bad", Title: "T"}}}
		assert.Error(t, v.Validate())
	})
	t.Run("parent_not_found", func(t *testing.T) {
		v := WithOrderContacts{Contacts: []*OrderContact{validOrderContact("c1", "missing")}}
		assert.Error(t, v.Validate())
	})
}

func TestWithOrderContacts_Updates_Cov(t *testing.T) {
	v := WithOrderContacts{Contacts: []*OrderContact{validOrderContact("c1", "")}}
	updates := v.Updates()
	assert.Len(t, updates, 1)
}

func TestWithOrderContacts_GetContactByID_Cov(t *testing.T) {
	c1 := validOrderContact("c1", "")
	v := WithOrderContacts{Contacts: []*OrderContact{c1}}
	i, got := v.GetContactByID("c1")
	assert.Equal(t, 0, i)
	assert.Same(t, c1, got)
	i, got = v.GetContactByID("cX")
	assert.Equal(t, -1, i)
	assert.Nil(t, got)
}

func TestWithOrderContacts_MustGetContactByID_Cov(t *testing.T) {
	c1 := validOrderContact("c1", "")
	v := WithOrderContacts{Contacts: []*OrderContact{c1}}
	assert.Same(t, c1, v.MustGetContactByID("c1"))
	assert.Panics(t, func() { v.MustGetContactByID(" ") })
	assert.Panics(t, func() { v.MustGetContactByID("cX") })
}

func TestWithOrderContacts_GetContactByParentID_Cov(t *testing.T) {
	c1 := validOrderContact("c1", "p1")
	v := WithOrderContacts{Contacts: []*OrderContact{validOrderContact("p1", ""), c1}}
	i, got := v.GetContactByParentID("p1")
	assert.Equal(t, 1, i)
	assert.Same(t, c1, got)
	i, got = v.GetContactByParentID("pX")
	assert.Equal(t, -1, i)
	assert.Nil(t, got)
}
