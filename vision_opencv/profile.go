//go:build !matprofile

package vision_opencv

import (
	"testing"
)

func PrintProfile() {
	// do nothing
}

func FailOnMemoryLeak(t *testing.T) {
	t.Error("Not implemented!")
}
