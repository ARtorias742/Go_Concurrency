package main

import (
	"testing"
)

func TestChannelSendReceive(t *testing.T) {
	ch := make(chan int, 1)
	ch <- 42
	val := <-ch
	
	if val != 42 {
		t.Errorf("Expected 42, got %d", val)
	}
}
