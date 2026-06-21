package hour4_math

import (
	"fmt"
	"testing"
)

func TestCUDAVersionArithmetic(t *testing.T) {
	testCases := []struct {
		v int
		expected string
	}{
		{11000, "11.0"},
		{12010, "12.1"},
		{12005, "12.0"},
		{0, "0.0"},
		{-1, "0.0"},
	}

	for _, tc := range testCases {
		major := tc.v / 1000
		minor := tc.v % 1000 / 10
		result := fmt.Sprintf("%d.%d", major, minor)
		t.Logf("v=%d -> %s", tc.v, result)
	}
}
