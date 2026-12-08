package main

import (
	"runtime"
	"testing"
)

// Throwaway test for checking the ci-result job on GitHub. Do not merge.
func TestCIResultCheck(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Fatal("deliberate failure on Windows to check ci-result")
	}
}
