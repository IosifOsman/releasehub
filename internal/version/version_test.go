package version

import (
	"errors"
	"testing"
)

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want int
	}{
		{"Equals", "1.2.3", "1.2.3", 0},
		{"Lower patch", "1.2.3", "1.2.4", -1},
		{"Bigger patch", "1.2.3", "1.2.2", 1},
		{"Lower minor", "1.2.3", "1.3.3", -1},
		{"Bigger major", "1.2.3", "0.2.3", 1},
		{"two-digit minor beats one-digit", "1.10.1", "1.9.1", 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Compare(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("CompareVersions(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestParsePort(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int
		wantErr error // nil means "expect success"
	}{
		{"valid", "8080", 8080, nil},
		{"lowest allowed", "1", 1, nil},
		{"highest allowed", "65535", 65535, nil},
		{"zero", "0", 0, ErrInvalidPort},
		{"one too high", "65536", 0, ErrInvalidPort},
		{"not a number", "abc", 0, ErrInvalidPort},
		{"empty", "", 0, ErrInvalidPort},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParsePort(tt.input)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParsePort(%q) error = %v, want %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParsePort(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseVersion(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    Version
		wantErr error
	}{
		{"Successful parse", "1.2.3", Version{1, 2, 3}, nil},
		{"Failed parse - missing patch", "1.2", Version{}, ErrInvalid},
		{"Failed parse - extra part after patch", "1.2.3.4", Version{}, ErrInvalid},
		{"all zeros", "0.0.0", Version{0, 0, 0}, nil},
		{"multi-digit parts", "1.10.200", Version{1, 10, 200}, nil}, {"Failed parse - invalid patch", "1.2.3-alpha", Version{}, ErrInvalid},
		{"Failed parse - incomplete version", "1.2.", Version{}, ErrInvalid},
		{"Failed parse - negative version", "-1.2.3", Version{}, ErrInvalid},
		{"Failed parse - empty version", "", Version{}, ErrInvalid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseVersion(%q) error = %v, want %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseVersion(%q) = %v, want %v", tt.input, got, tt.want)
			}
		})
	}
}
