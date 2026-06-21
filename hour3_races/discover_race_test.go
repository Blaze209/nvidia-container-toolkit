package hour3_races

import (
	"sync"
	"testing"
)

type mockDiscover struct {
	count int
	mu    sync.Mutex
}

func (m *mockDiscover) Devices() ([]Device, error) {
	m.mu.Lock()
	m.count++
	m.mu.Unlock()
	return []Device{}, nil
}
func (m *mockDiscover) EnvVars() ([]EnvVar, error) { return nil, nil }
func (m *mockDiscover) Hooks() ([]Hook, error)     { return nil, nil }
func (m *mockDiscover) Mounts() ([]Mount, error)   { return nil, nil }

func TestCacheRace(t *testing.T) {
	md := &mockDiscover{}
	c := WithCache(md)

	var wg sync.WaitGroup
	iterations := 100
	concurrency := 10

	wg.Add(concurrency)
	for i := 0; i < concurrency; i++ {
		go func() {
			defer wg.Done()
			for j := 0; j < iterations; j++ {
				_, _ = c.Devices()
			}
		}()
	}

	wg.Wait()
	if md.count != 1 {
		t.Logf("Warning: mockDiscover.Devices() called %d times instead of 1", md.count)
	}
}
