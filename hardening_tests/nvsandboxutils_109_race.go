package hardening_tests

import (
	"sync"
	"testing"

	"github.com/NVIDIA/nvidia-container-toolkit/internal/nvsandboxutils"
)

func TestNvsandboxutilsRace(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			lib := nvsandboxutils.New()
			_ = lib.Init("/dev/null")
			_ = lib.Shutdown()
		}()
	}
	wg.Wait()
}
