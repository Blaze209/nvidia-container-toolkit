package hour4_math

import (
	"testing"

	"github.com/NVIDIA/nvidia-container-toolkit/internal/nvcaps"
)

func TestMigCapArithmetic(t *testing.T) {
	testCases := []struct {
		name string
		gpu  int
		gi   int
		ci   int
	}{
		{"Normal", 0, 1, 2},
		{"Zero", 0, 0, 0},
		{"Large", 1000, 2000, 3000},
		{"Negative", -1, -2, -3},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			giCap := nvcaps.NewGPUInstanceCap(tc.gpu, tc.gi)
			ciCap := nvcaps.NewComputeInstanceCap(tc.gpu, tc.gi, tc.ci)

			t.Logf("GI Cap: %s", giCap)
			t.Logf("CI Cap: %s", ciCap)

			_ = giCap.ProcPath()
			_ = ciCap.ProcPath()
		})
	}
}

func TestMigMinorDevicePath(t *testing.T) {
	testCases := []struct {
		name  string
		minor int
	}{
		{"Zero", 0},
		{"MaxInt", 2147483647},
		{"Negative", -1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			path := nvcaps.MigMinor(tc.minor).DevicePath()
			t.Logf("Minor %d -> %s", tc.minor, path)
		})
	}
}
