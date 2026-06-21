package hour1_crashes

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/NVIDIA/nvidia-container-toolkit/internal/ldconfig"
)

func TestLdconfigFuzz(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "ldconfig-test")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	// Create a dummy ldconfig
	dummyLdconfig := filepath.Join(tmpDir, "ldconfig")
	err = os.WriteFile(dummyLdconfig, []byte("#!/bin/sh\nexit 0"), 0755)
	if err != nil {
		t.Fatal(err)
	}

	testCases := []struct {
		name          string
		containerRoot string
		ldconfigPath  string
		dirs          []string
	}{
		{"Empty", "", "", nil},
		{"RootOnly", "/", dummyLdconfig, nil},
		{"NonExistentRoot", "/tmp/does-not-exist-hopefully-12345", dummyLdconfig, []string{"/lib"}},
		{"MaxDirs", tmpDir, dummyLdconfig, make([]string, 10000)},
		{"NullByteDir", tmpDir, dummyLdconfig, []string{"/lib\x00"}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"reexec-name", "--ldconfig-path", tc.ldconfigPath, "--container-root", tc.containerRoot}
			args = append(args, tc.dirs...)

			l, err := ldconfig.NewFromArgs(args...)
			if err != nil {
				t.Logf("NewFromArgs returned error: %v", err)
				return
			}

			// We don't call UpdateLDCache because it requires root and pivots
			_ = l
		})
	}
}
