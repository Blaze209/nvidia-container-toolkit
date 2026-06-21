# Phase 1: Understand & Map

## 1. Software Overview
The NVIDIA Container Toolkit allows users to build and run GPU-accelerated containers. It provides a set of utilities to configure container runtimes (Docker, containerd, CRI-O) to leverage NVIDIA GPUs.

**Users:**
- System administrators and DevOps engineers setting up GPU nodes.
- Orchestration platforms like Kubernetes (via CDI or runtime hooks).
- Developers running GPU-accelerated workloads locally.

## 2. Source Files & Architecture
- **Language:** Go
- **Frameworks:**
  - `urfave/cli/v3` for CLI commands.
  - `sirupsen/logrus` for logging.
  - `pelletier/go-toml` for TOML parsing.
  - `NVIDIA/go-nvlib` and `NVIDIA/go-nvml` for NVIDIA-specific hardware/driver interaction.

**Key Directories:**
- `cmd/`: CLI entry points for various utilities.
- `pkg/`: Publicly reusable packages (config management, CDI generation).
- `internal/`: Internal logic for device discovery, OCI spec modification, and logging.
- `api/`: API definitions, primarily for configuration.

## 3. Entry Points
| Entry Point | Location | Description |
|---|---|---|
| **CLI Arguments** | `cmd/nvidia-ctk`, `cmd/nvidia-container-runtime` | Primary user interaction for configuration and runtime execution. |
| **Env Vars** | `cmd/nvidia-ctk/main.go`, `internal/modifier/cdi.go` | `NVIDIA_CTK_CONFIG`, `NVIDIA_GDS`, `NVIDIA_MOFED`, etc. |
| **Config Files** | `/etc/nvidia-container-runtime/config.toml` | Global configuration for the toolkit. |
| **OCI Spec** | `cmd/nvidia-container-runtime-hook` | Input from container runtimes during the lifecycle of a container. |

## 4. Data Flow: `nvidia-ctk runtime configure`
1. **Input:** User provides CLI flags like `--runtime`, `--config`, and `--nvidia-runtime-path`.
2. **Transform:**
   - `cmd/nvidia-ctk/runtime/configure/configure.go:validateFlags` ensures provided paths are absolute and the runtime is supported.
   - `pkg/config/engine` (e.g., `containerd/containerd.go`) loads the existing configuration file.
   - Logic in `AddRuntime` modifies the internal representation of the configuration to include the NVIDIA runtime.
3. **Output:** The updated configuration is written back to the filesystem (e.g., `/etc/containerd/config.toml`) or printed to STDOUT if `--dry-run` is used.

## 5. Data Flow: CDI Generation
1. **Input:** `nvidia-ctk cdi generate` triggered with device discovery flags.
2. **Transform:**
   - `internal/discover` scans the host for NVIDIA devices and libraries.
   - `internal/modifier` generates the CDI specification based on discovered entities.
3. **Output:** A JSON-formatted CDI spec is written to `/etc/cdi/nvidia.json` or equivalent.
