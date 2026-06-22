package hardening_tests

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/NVIDIA/nvidia-container-toolkit/internal/config/image"
)

func TestCUDAImageCDIBypass(t *testing.T) {
	// An unprivileged container requesting devices via environment variables should be ignored.
	// However, requesting via CDI annotations might bypass this.

	opts := []image.Option{
		image.WithPrivileged(false),
		image.WithAcceptEnvvarUnprivileged(false),
		image.WithEnv([]string{"NVIDIA_VISIBLE_DEVICES=0"}),
		image.WithAnnotations(map[string]string{
			"nvidia.com/gpu": "nvidia.com/gpu=0",
		}),
		image.WithAnnotationsPrefixes("nvidia.com/"),
	}

	cuda, err := image.New(opts...)
	require.NoError(t, err)

	// VisibleDevices() should return nil for unprivileged containers if only env vars are used.
	// But it currently returns CDI annotations regardless of privilege.
	devices := cuda.VisibleDevices()

	// If it's NOT nil, it means it bypassed the privilege check that applies to env vars.
	if len(devices) > 0 {
		t.Errorf("CDI annotations bypassed privilege check: got %v", devices)
	}
}
