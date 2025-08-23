package provider

import "testing"

func TestSplitImportID(t *testing.T) {
	tests := []struct {
		id      string
		wantErr bool
	}{
		{"example.com:123", false},
		{"example.com:", true},
		{":123", true},
		{"example.com:123:extra", true},
		{"", true},
	}

	for _, tt := range tests {
		_, err := splitImportID(tt.id)
		if tt.wantErr && err == nil {
			t.Errorf("splitImportID(%q) expected error, got nil", tt.id)
		}
		if !tt.wantErr && err != nil {
			t.Errorf("splitImportID(%q) unexpected error: %v", tt.id, err)
		}
	}
}
