package main

import (
	"testing"
)

func TestMainVersion(t *testing.T) {
	if Version == "" {
		t.Errorf("Expected Version to be non-empty")
	}
}
