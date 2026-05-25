//go:build matprofile

package vision_opencv

import (
	"bytes"
	"fmt"
	"testing"

	"gocv.io/x/gocv"
)

func PrintProfile() {
	var b bytes.Buffer
	gocv.MatProfile.WriteTo(&b, 1)
	fmt.Print(b.String())
}

func FailOnMemoryLeak(t *testing.T) {
	if gocv.MatProfile.Count() != 0 {
		t.Errorf("not all gocv.io/x/gocv.Mat objects have been freed, total %d", gocv.MatProfile.Count())
	}
}
