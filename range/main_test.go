package main

import "testing"

// 構造体が生成できるかを確認する
func TestNewRange(t *testing.T) {
	tests := []struct {
		name          string
		lowerEndpoint int
		upperEndpoint int
		expectValid   bool
	}{
		{
			name:          "lower < upper",
			lowerEndpoint: 1,
			upperEndpoint: 10,
			expectValid:   true,
		},
		{
			name:          "lower == upper",
			lowerEndpoint: 5,
			upperEndpoint: 5,
			expectValid:   true,
		},
		{
			name:          "lower > upper",
			lowerEndpoint: 10,
			upperEndpoint: 1,
			expectValid:   false,
		},
		{
			name:          "negative range",
			lowerEndpoint: -10,
			upperEndpoint: -1,
			expectValid:   true,
		},
		{
			name:          "zero range",
			lowerEndpoint: 0,
			upperEndpoint: 0,
			expectValid:   true,
		},
	}

	for _, tt := range tests {
		r, err := NewRange(tt.lowerEndpoint, tt.upperEndpoint)
		if tt.expectValid {
			if err != nil {
				t.Errorf("%s: NewRange(%d, %d) returned error: %v; want valid", tt.name, tt.lowerEndpoint, tt.upperEndpoint, err)
			}

			if r.lowerEndpoint != tt.lowerEndpoint || r.upperEndpoint != tt.upperEndpoint {
				t.Errorf("%s: NewRange(%d, %d) = [%d, %d]; want [%d, %d]", tt.name, tt.lowerEndpoint, tt.upperEndpoint, r.lowerEndpoint, r.upperEndpoint, tt.lowerEndpoint, tt.upperEndpoint)
			}
		} else {
			if err == nil {
				t.Errorf("%s: NewRange(%d, %d) did not return error; want error", tt.name, tt.lowerEndpoint, tt.upperEndpoint)
			}
		}
	}
}
