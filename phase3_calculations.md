# Phase 3: Calculations & State

## 1. Arithmetic Operations
The codebase uses minimal complex arithmetic. Most operations are related to:
- **String Concatenation:** Building paths and environment variables (e.g., `"v" + strings.TrimPrefix(version, "v")`).
- **Version Parsing:**
  - `pkg/nvcdi/lib-csv.go`: `major := v / 1000`, `minor := v % 1000 / 10`.
  - `internal/cuda/cuda.go`: `major := version / 1000`, `minor := version % 100 / 10`.
- **Resource Counters:**
  - `mixedcsvlib.getAllDeviceIndices()`: Iterates from 0 to `numDevices`.

## 2. State Changes & Management
- **Configuration Trees:** `pkg/config` uses a tree structure to represent TOML/JSON configs. State changes occur when adding runtimes (`AddRuntime`) or enabling CDI (`EnableCDI`).
- **CDI Spec Generation:** State is built up in `nvcdi.Lib` and its generators (e.g., `csvDeviceGenerator`) by collecting discovered entities (libraries, devices, hooks) before flushing to a file.
- **Logger State:** The logger level is a global-like state set at the beginning of CLI execution.

## 3. Potential Issues
### Overflow/Underflow
- Version numbers are usually small integers from NVML (e.g., 12000 for CUDA 12.0). Overflow is highly unlikely for 32-bit or 64-bit integers.
- Loop counters are bounded by the number of GPUs, which is typically small (< 1024).

### Precision & Rounding
- Version calculations use integer division, which is appropriate for extracting major/minor versions from the NVML encoded format.

### Division by Zero
- The code uses hardcoded divisors (1000, 100, 10) in version parsing. No user-controlled denominators were found in arithmetic operations.

## 4. Concurrency & Shared State
- Most CLI tools in the toolkit are single-threaded or use local state within a command's execution.
- `internal/edits` and `pkg/lookup` appear to use local slices/maps during discovery.
- **Risk:** If the toolkit were used as a long-running library (e.g., in an NRI plugin), concurrent access to shared config trees or discovery caches would need careful synchronization. Currently, CLI usage mitigates this.
