package hour1_crashes

import (
	"fmt"
	"testing"

	"github.com/NVIDIA/nvidia-container-toolkit/internal/discover"
	"github.com/NVIDIA/nvidia-container-toolkit/internal/logger"
)

type mockVisibleDevices struct {
	minors []string
}

func (m mockVisibleDevices) Has(id string) bool {
	for _, minor := range m.minors {
		if minor == id {
			return true
		}
	}
	return false
}

func (m mockVisibleDevices) List() []string {
	return m.minors
}

func TestCharDeviceDiscovererLarge(t *testing.T) {
	l := logger.New()

	// Test with a large number of patterns
	patterns := make([]string, 1000)
	for i := 0; i < 1000; i++ {
		patterns[i] = fmt.Sprintf("/dev/nvidia%d", i)
	}

	d := discover.NewCharDeviceDiscoverer(l, "/", patterns)
	_, _ = d.Devices()
}
