package const4logistus

import "testing"

func TestExtensionID(t *testing.T) {
	if ExtensionID != "logistus" {
		t.Fatalf("expected logistus, got %s", ExtensionID)
	}
}
