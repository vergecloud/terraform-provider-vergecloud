package provider

import (
	"testing"
)

func TestProvider(t *testing.T) {
	// This test just ensures that the provider can be instantiated without error
	provider := New("test")()
	if provider == nil {
		t.Fatal("Provider should not be nil")
	}
}
