package models

import (
	"encoding/json"
	"testing"
)

func TestCacheSettings_UnmarshalJSON_cacheMaxSizeFlexible(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want int64
	}{
		{"number", `{"cache_max_size":104857600}`, 104857600},
		{"string_digits", `{"cache_max_size":"104857600"}`, 104857600},
		{"string_with_comma_typo", `{"cache_max_size":"104857600,"}`, 104857600},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var c CacheSettings
			if err := json.Unmarshal([]byte(tt.raw), &c); err != nil {
				t.Fatal(err)
			}
			if c.CacheMaxSize != tt.want {
				t.Fatalf("CacheMaxSize: got %d want %d", c.CacheMaxSize, tt.want)
			}
		})
	}
}
