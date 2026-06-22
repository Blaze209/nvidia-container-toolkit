package nvsandboxutils

import (
	"sync"
	"testing"
)

func TestRaceOnErrorStringFunc(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			l := newLibrary()
			l.dl = &dynamicLibraryMock{
				OpenFunc: func() error { return nil },
				CloseFunc: func() error { return nil },
			}
			_ = l.load()
			_ = l.close()
		}()

		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = Ret(0).Error() // Reads errorStringFunc
		}()
	}
	wg.Wait()
}
