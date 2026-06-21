package hour2_bypasses

import (
	"testing"

	"github.com/NVIDIA/nvidia-container-toolkit/cmd/nvidia-ctk/config/flags"
)

func TestConfigFlagsValidate(t *testing.T) {
	testCases := []struct {
		name    string
		options flags.Options
		valid   bool
	}{
		{"Valid", flags.Options{Config: "in", Output: "out", InPlace: false}, true},
		{"InPlaceAndOutput", flags.Options{Config: "in", Output: "out", InPlace: true}, false},
		{"InPlaceOnly", flags.Options{Config: "in", InPlace: true}, true},
		{"OutputOnly", flags.Options{Output: "out"}, true},
		{"Empty", flags.Options{}, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.options.Validate()
			if (err == nil) != tc.valid {
				t.Errorf("Validate() = %v; want valid=%v", err, tc.valid)
			}
		})
	}
}
