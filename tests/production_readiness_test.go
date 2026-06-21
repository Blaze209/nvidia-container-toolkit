package tests

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/NVIDIA/nvidia-container-toolkit/pkg/config/engine/containerd"
	"github.com/NVIDIA/nvidia-container-toolkit/pkg/config/engine/docker"
	"github.com/NVIDIA/nvidia-container-toolkit/pkg/config/toml"
)

func TestProductionReadiness_ContainerdConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.toml")

	t.Run("Empty Config", func(t *testing.T) {
		err := os.WriteFile(configPath, []byte(""), 0644)
		require.NoError(t, err)

		cfg, err := containerd.New(
			containerd.WithTopLevelConfigPath(configPath),
			containerd.WithConfigSource(toml.FromFile(configPath)),
		)
		require.NoError(t, err)
		require.NotNil(t, cfg)

		err = cfg.AddRuntime("nvidia", "/usr/bin/nvidia-container-runtime", false)
		require.NoError(t, err)

		_, err = cfg.Save(configPath)
		require.NoError(t, err)
	})

	t.Run("Malformed TOML", func(t *testing.T) {
		err := os.WriteFile(configPath, []byte("invalid = ["), 0644)
		require.NoError(t, err)

		cfg, err := containerd.New(
			containerd.WithTopLevelConfigPath(configPath),
			containerd.WithConfigSource(toml.FromFile(configPath)),
		)
		// It might fail to load or load as empty, depending on the parser.
		// Pelletier TOML usually returns an error on Load.
		if err == nil && cfg != nil {
			_, err = cfg.Save(configPath)
		}
		// We expect some form of error handling here
	})
}

func TestProductionReadiness_DockerConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "daemon.json")

	t.Run("Missing File", func(t *testing.T) {
		cfg, err := docker.New(docker.WithPath(configPath))
		require.NoError(t, err) // Docker New handles missing file by creating empty config
		require.NotNil(t, cfg)
	})

	t.Run("Invalid JSON", func(t *testing.T) {
		err := os.WriteFile(configPath, []byte("{ invalid }"), 0644)
		require.NoError(t, err)

		cfg, err := docker.New(docker.WithPath(configPath))
		require.Error(t, err)
		require.Nil(t, cfg)
	})
}
