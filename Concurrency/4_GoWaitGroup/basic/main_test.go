package main

import (
	"sync"
	"testing"
)

func TestWaitGroupWait(t *testing.T) {
	var wg sync.WaitGroup
	done := make(chan bool)
	
	wg.Add(1)
	go func() {
		defer wg.Done()
		done <- true
	}()
	
	go func() {
		wg.Wait()
		close(done)
	}()
	
	<-done
	// If we reach here, WaitGroup worked correctly
}
