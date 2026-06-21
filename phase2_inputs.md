# Phase 2: Input & Validation Analysis

## 1. User-Controlled Inputs
User input primarily enters via CLI flags and environment variables. Key inputs include:
- `output` path for CDI specs.
- `driver-root` and `dev-root` for entity discovery.
- `nvidia-cdi-hook-path` and `ldconfig-path` for CDI hooks.
- `runtime` name and `config` file path for runtime configuration.

## 2. Validation Documentation
| Input | Validation Logic | Source |
|---|---|---|
| `format` | Case-insensitive check against `json` or `yaml`. | `cmd/nvidia-ctk/cdi/generate/generate.go:validateFlags` |
| `mode` | Checked against `nvcdi.AllModes`. | `cmd/nvidia-ctk/cdi/generate/generate.go:validateFlags` |
| `vendor` / `class` | Checked via `cdi.ValidateVendorName` and `cdi.ValidateClassName`. | `cmd/nvidia-ctk/cdi/generate/generate.go:validateFlags` |
| `runtime` | Checked against a fixed list `[containerd, crio, docker]`. | `cmd/nvidia-ctk/runtime/configure/configure.go:validateFlags` |
| `nvidia-runtime-path`| Required to be an absolute path for certain runtimes. | `cmd/nvidia-ctk/runtime/configure/configure.go:validateFlags` |

## 3. Dangerous Input Sinks
### File Paths
- `output` path in `nvidia-ctk cdi generate`: Used directly in `spec.Save(opts.output)`. While it doesn't appear to have strict path traversal checks, the tool is typically run with high privileges where the user can already write anywhere.
- `driver-root` and `dev-root`: Used in `filepath.Join` throughout `pkg/nvcdi`. If these are set to user-controlled directories, the toolkit will read from those locations.

### Command Construction
- `pkg/config/toml/source-cli.go`: Uses `exec.Command(c.command, c.args...)`. The `c.command` and `c.args` can be influenced by CLI flags like `--executable-path` in `nvidia-ctk runtime configure`.
- **Note:** The code includes a `nolint:gosec` comment, indicating awareness of potential tainted input.

## 4. Validation Discrepancies
- In `nvidia-ctk runtime configure`, the `nvidia-runtime-path` is only checked for being absolute if the runtime is `containerd` or `crio`. For `docker`, it is used without this check (though Docker handles its own config).
- Some CLI flags allow arbitrary strings that are later used in shell commands or path joins (e.g., `ldconfig-path`) without rigorous sanitization beyond existence or "absolute path" checks.
