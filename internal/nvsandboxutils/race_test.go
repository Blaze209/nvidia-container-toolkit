package nvsandboxutils

import (
	"sync"
	"testing"
)

func TestErrorStringRace(t *testing.T) {
	dl := &dynamicLibraryMock{
		OpenFunc: func() error {
			return nil
		},
		CloseFunc: func() error {
			return nil
		},
	}
	l := newTestLibrary(dl)

	var wg sync.WaitGroup
	wg.Add(2)

	stop := make(chan struct{})

	// Thread 1: Repeatedly call Error() which reads errorStringFunc
	go func() {
		defer wg.Done()
		for {
			select {
			case <-stop:
				return
			default:
				_ = SUCCESS.Error()
			}
		}
	}()

	// Thread 2: Repeatedly call load/close which write errorStringFunc
	go func() {
		defer wg.Done()
		for i := 0; i < 1000; i++ {
			_ = l.load()
			_ = l.close()
		}
		close(stop)
	}()

	wg.Wait()
}
