package hour1_crashes

import (
	"fmt"
	"strings"
	"testing"

	"tags.cncf.io/container-device-interface/specs-go"
	"github.com/NVIDIA/nvidia-container-toolkit/pkg/nvcdi/transform/root"
)

func TestTransformerFuzz(t *testing.T) {
	testCases := []struct {
		name       string
		root       string
		targetRoot string
		path       string
	}{
		{"ZeroValues", "", "", ""},
		{"MaxIntPath", "root", "target", strings.Repeat("a", 1024*1024)}, // 1MB string
		{"NullBytes", "\x00", "\x00", "some/\x00/path"},
		{"DeepTraversal", "/", "/", "../../../../../etc/passwd"},
		{"ExtremeUnicode", "🌐", "🚀", "🌐/sub/path"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("Recovered from panic in %s: %v", tc.name, r)
				}
			}()

			transformer := root.New(
				root.WithRoot(tc.root),
				root.WithTargetRoot(tc.targetRoot),
			)

			spec := &specs.Spec{
				Version: "1.0.0",
				Kind:    "nvidia.com/gpu",
				ContainerEdits: specs.ContainerEdits{
					Mounts: []*specs.Mount{
						{HostPath: tc.path, ContainerPath: "/dest"},
					},
				},
			}

			err := transformer.Transform(spec)
			if err != nil {
				t.Logf("Transform returned error (expected/acceptable): %v", err)
			}
		})
	}
}

func TestTransformerLargeSpec(t *testing.T) {
	// Massively oversized input (1M element arrays)
	transformer := root.New(root.WithRoot("/old"), root.WithTargetRoot("/new"))

	spec := &specs.Spec{
		Version: "1.0.0",
		Kind:    "nvidia.com/gpu",
	}

	largeCount := 1000000
	spec.ContainerEdits.Mounts = make([]*specs.Mount, largeCount)
	for i := 0; i < largeCount; i++ {
		spec.ContainerEdits.Mounts[i] = &specs.Mount{
			HostPath:      fmt.Sprintf("/old/path/%d", i),
			ContainerPath: fmt.Sprintf("/dest/%d", i),
		}
	}

	err := transformer.Transform(spec)
	if err != nil {
		t.Errorf("Transform failed on large spec: %v", err)
	}
}

func TestTransformerMalformed(t *testing.T) {
	transformer := root.New(root.WithRoot("/"), root.WithTargetRoot("/"))

	// Truncated / nil structures
	err := transformer.Transform(nil)
	if err != nil {
		t.Errorf("Transform(nil) failed: %v", err)
	}

	spec := &specs.Spec{}
	err = transformer.Transform(spec)
	if err != nil {
		t.Errorf("Transform(empty spec) failed: %v", err)
	}
}
