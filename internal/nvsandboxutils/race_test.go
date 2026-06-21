package nvsandboxutils

import (
	"sync"
	"testing"
)

type mockDL struct {
	openCount  int
	closeCount int
}

func (m *mockDL) Lookup(name string) error { return nil }
func (m *mockDL) Open() error {
	m.openCount++
	return nil
}
func (m *mockDL) Close() error {
	m.closeCount++
	return nil
}

func TestErrorStringFuncRace(t *testing.T) {
	l := newLibrary()
	l.dl = &mockDL{}

	var wg sync.WaitGroup
	iterations := 100

	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			_ = l.load()
			_ = l.close()
		}
	}()

	go func() {
		defer wg.Done()
		for i := 0; i < iterations; i++ {
			_ = SUCCESS.Error()
		}
	}()

	wg.Wait()
}
