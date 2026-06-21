package hour2_bypasses

import (
	"testing"

	"github.com/NVIDIA/nvidia-container-toolkit/internal/requirements/constraints"
)

func TestVersionPropertyValidate(t *testing.T) {
	testCases := []struct {
		name    string
		version string
		valid   bool
	}{
		{"ValidSimple", "1.2.3", true},
		{"ValidWithV", "v1.2.3", true},
		{"Empty", "", false},
		{"TooManyDots", "1.2.3.4", false},
		{"Alpha", "abc", false},
		{"LeadingZero", "v01.2.3", false}, // semver usually doesn't like leading zeros
		{"ExtremeLarge", "9999999999999999999.999999999999999999.99999999999999999", false},
		{"NullByte", "1.2\x00.3", false},
	}

	p := constraints.NewVersionProperty("cuda", "11.0")

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := p.Validate(tc.version)
			if (err == nil) != tc.valid {
				t.Errorf("Validate(%q) = %v; want valid=%v", tc.version, err, tc.valid)
			}
		})
	}
}

func TestVersionPropertyCompareTo(t *testing.T) {
	p := constraints.NewVersionProperty("cuda", "11.0")

	testCases := []struct {
		name  string
		other string
		fail  bool
	}{
		{"Normal", "12.0", false},
		{"Malformed", "not-a-version", true},
		{"Empty", "", true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("CompareTo(%q) panicked: %v", tc.other, r)
				}
			}()
			_, err := p.CompareTo(tc.other)
			if (err != nil) != tc.fail {
				t.Errorf("CompareTo(%q) error = %v; want fail=%v", tc.other, err, tc.fail)
			}
		})
	}
}
