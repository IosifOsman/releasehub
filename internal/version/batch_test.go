package version

import (
	"context"
	"errors"
	"testing"
)

func TestParseAll(t *testing.T) {
	tests := []struct {
		name         string
		inputs       []string
		totalWorkers int
		expected     []Result
	}{
		{
			name:         "parse all versions",
			inputs:       []string{"1.0.0", "2.0.0", "3.0.0"},
			totalWorkers: 2,
			expected: []Result{
				{"1.0.0", Version{1, 0, 0}, nil},
				{"2.0.0", Version{2, 0, 0}, nil},
				{"3.0.0", Version{3, 0, 0}, nil},
			},
		},
		{
			name:         "parse empty versions",
			inputs:       []string{"", ""},
			totalWorkers: 1,
			expected: []Result{
				{"", Version{0, 0, 0}, ErrInvalid},
				{"", Version{0, 0, 0}, ErrInvalid},
			},
		},
		{
			name:         "no input for testing",
			inputs:       []string{},
			totalWorkers: 1,
			expected:     []Result{},
		},
		{
			name:         "single input - single worker",
			inputs:       []string{"1.2.3"},
			totalWorkers: 1,
			expected: []Result{
				{"1.2.3", Version{1, 2, 3}, nil},
			},
		},
		{
			name:         "invalid inputs",
			inputs:       []string{"1.2.3.4", "A.B.C", "1.2"},
			totalWorkers: 1,
			expected: []Result{
				{"1.2.3.4", Version{0, 0, 0}, ErrInvalid},
				{"A.B.C", Version{0, 0, 0}, ErrInvalid},
				{"1.2", Version{0, 0, 0}, ErrInvalid},
			},
		},
		{
			name:         "more workers than inputs",
			inputs:       []string{"1.0.0", "2.0.0"},
			totalWorkers: 10,
			expected: []Result{
				{"1.0.0", Version{1, 0, 0}, nil},
				{"2.0.0", Version{2, 0, 0}, nil},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			results := ParseAll(ctx, tt.inputs, tt.totalWorkers)
			if len(results) != len(tt.expected) {
				t.Fatalf("expected %d results, got %d", len(tt.expected), len(results))
			}
			for i, got := range results {
				want := tt.expected[i]
				if got.Input != want.Input || got.Version != want.Version {
					t.Errorf("result %d = %+v, want %+v", i, got, want)
				}
				if !errors.Is(got.Err, want.Err) {
					t.Errorf("result %d error = %v, want %v", i, got.Err, want.Err)
				}
			}
		})
	}
}
