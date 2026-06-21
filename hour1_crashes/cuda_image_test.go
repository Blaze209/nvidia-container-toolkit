package hour1_crashes

import (
	"fmt"
	"strings"
	"testing"

	"github.com/opencontainers/runtime-spec/specs-go"
	"github.com/NVIDIA/nvidia-container-toolkit/internal/config/image"
)

func TestCUDAImageFuzz(t *testing.T) {
	testCases := []struct {
		name string
		env  []string
	}{
		{"EmptyEnv", []string{}},
		{"NilEnv", nil},
		{"LargeEnvValue", []string{"NVIDIA_VISIBLE_DEVICES=" + strings.Repeat("0,", 1000000)}},
		{"MalformedEnv", []string{"INVALID", "=VALUE", "KEY="}},
		{"MaxIntVersion", []string{"CUDA_VERSION=18446744073709551615.18446744073709551615"}},
		{"NullBytesEnv", []string{"NVIDIA_DRIVER_CAPABILITIES=compute\x00utility"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			spec := &specs.Spec{
				Process: &specs.Process{
					Env: tc.env,
				},
			}

			cuda, err := image.NewCUDAImageFromSpec(spec)
			if err != nil {
				t.Logf("NewCUDAImageFromSpec returned error: %v", err)
				return
			}

			// Call various methods to check for panics
			_ = cuda.VisibleDevices()
			_ = cuda.GetDriverCapabilities()
			_, _ = cuda.GetRequirements()
			_ = cuda.IsLegacy()
		})
	}
}

func TestCUDAImageLargeAnnotations(t *testing.T) {
	annotations := make(map[string]string)
	for i := 0; i < 10000; i++ {
		annotations[fmt.Sprintf("nvidia.com/gpu.%d", i)] = "0"
	}

	spec := &specs.Spec{
		Annotations: annotations,
	}

	cuda, _ := image.NewCUDAImageFromSpec(spec, image.WithAnnotationsPrefixes("nvidia.com/gpu"))
	_ = cuda.VisibleDevices()
}
