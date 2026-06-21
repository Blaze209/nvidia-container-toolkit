package hour5_permissions

import (
	"testing"

	"github.com/opencontainers/runtime-spec/specs-go"
	"github.com/NVIDIA/nvidia-container-toolkit/internal/config/image"
)

func TestIsPrivilegedInconsistency(t *testing.T) {
	testCases := []struct {
		name     string
		bounding []string
		expected bool
	}{
		{"Privileged", []string{"CAP_SYS_ADMIN"}, true},
		{"NotPrivileged", []string{"CAP_CHOWN"}, false},
		{"EmptyCaps", []string{}, false},
		{"LowerLayer", []string{"cap_sys_admin"}, false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			spec := &specs.Spec{
				Process: &specs.Process{
					Capabilities: &specs.LinuxCapabilities{
						Bounding: tc.bounding,
					},
				},
			}

			res := image.IsPrivileged(image.OCISpec(*spec))
			if res != tc.expected {
				t.Errorf("IsPrivileged() = %v; want %v", res, tc.expected)
			}
		})
	}
}

func TestVisibleDevicesPrivilegeBypass(t *testing.T) {
	env := []string{"NVIDIA_VISIBLE_DEVICES=0"}

	t.Run("UnprivilegedBlocked", func(t *testing.T) {
		cuda, _ := image.New(
			image.WithEnv(env),
			image.WithPrivileged(false),
			image.WithAcceptEnvvarUnprivileged(false),
		)

		devs := cuda.VisibleDevices()
		if devs != nil {
			t.Errorf("VisibleDevices() should be nil for unprivileged container, got %v", devs)
		}
	})

	t.Run("PrivilegedAllowed", func(t *testing.T) {
		cuda, _ := image.New(
			image.WithEnv(env),
			image.WithPrivileged(true),
			image.WithAcceptEnvvarUnprivileged(false),
		)

		devs := cuda.VisibleDevices()
		if devs == nil {
			t.Errorf("VisibleDevices() should NOT be nil for privileged container")
		}
	})

	t.Run("BypassViaAnnotations", func(t *testing.T) {
		annotations := map[string]string{
			"nvidia.com/gpu": "0",
		}
		cuda, _ := image.New(
			image.WithAnnotations(annotations),
			image.WithAnnotationsPrefixes("nvidia.com/gpu"),
			image.WithPrivileged(false),
			image.WithAcceptEnvvarUnprivileged(false),
		)

		devs := cuda.VisibleDevices()
		if devs != nil && len(devs) > 0 {
			t.Logf("Confirmed: Annotations bypass IsPrivileged check. Result: %v", devs)
		}
	})
}
