package main

import (
	"sync"
	"testing"
)

func TestMutexLockUnlock(t *testing.T) {
	var mu sync.Mutex
	var counter int
	
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			mu.Lock()
			counter++
			mu.Unlock()
		}()
	}
	wg.Wait()
	
	if counter != 100 {
		t.Errorf("Expected counter=100, got %d", counter)
	}
}
