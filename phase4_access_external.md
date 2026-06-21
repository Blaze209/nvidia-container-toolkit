# Phase 4: Access Control & External Calls

## 1. Access Control
- **Root Privileges:** Most operations (modifying `/etc`, calling `ldconfig`, creating device nodes) require root privileges. However, the code does not explicitly check for `os.Geteuid() == 0` in many places, instead relying on the underlying system call to fail if unauthorized.
- **Verification:** The caller is typically a container runtime (runc, containerd) running as root, or a system administrator. The toolkit trusts the environment in which it is executed.

## 2. Admin/Owner Functions
- `nvidia-ctk runtime configure`: Modifies system-wide container engine configurations. It is protected only by filesystem permissions of the target config files (e.g., `/etc/containerd/config.toml`).
- `nvidia-ctk system create-device-nodes`: Creates nodes in `/dev`. This is a highly privileged operation.

## 3. External Calls
### System Utilities
- **`ldconfig`:** Called to update the dynamic linker cache. In some flows, `ldconfig` is executed via `reexec` or `exec.Command`.
- **`nvidia-container-cli`:** The `nvidia-container-runtime-hook` heavily relies on this external binary to perform the actual container setup. It uses `syscall.Exec` to hand over control to it.

### Libraries
- **NVML (`libnvidia-ml.so`):** Used via `go-nvml` for device discovery and health monitoring.
- **NVLIB (`go-nvlib`):** Used for higher-level device abstractions.

## 4. Response Validation & Error Handling
- **External Binaries:** The toolkit generally checks the exit code of external commands. For `syscall.Exec`, the toolkit panics if it returns, as `Exec` is not supposed to return on success.
- **Library Calls:** NVML returns are checked against `nvml.SUCCESS`. Failures usually result in warnings (e.g., falling back to "pure CSV" mode if NVML fails) or errors that halt the current operation.
- **Risk:** If an external binary like `ldconfig` or `nvidia-container-cli` is replaced by a malicious one (via PATH manipulation or filesystem access), the toolkit will execute it with the toolkit's own privileges. The `nvidia-container-runtime-hook` tries to mitigate this by looking up the path or using a configured absolute path.
