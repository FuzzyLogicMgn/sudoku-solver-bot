package vision_opencv

import (
	"fmt"
	"os"
	"path"
	"strings"
	"testing"
)

const imagesPath = "../images"
const solutionsPath = "../images-text"

func TestParseSudokuImages(t *testing.T) {
	defer FailOnMemoryLeak(t)

	files, err := os.ReadDir(imagesPath)
	if err != nil {
		t.Error(err)
	}

	for _, f := range files {
		if IsImgExt(path.Ext(f.Name())) {
			imgPath := path.Join(imagesPath, f.Name())
			actualAns, err := ParseSudokuImageToStr(imgPath, false)
			if err != nil {
				t.Error(f.Name(), err)
				continue
			}

			ansPath := path.Join(solutionsPath, f.Name()+".txt")
			bytes, err := os.ReadFile(ansPath)
			if err != nil {
				t.Error(f.Name(), err)
				continue
			}
			expectedAns := strings.ReplaceAll(string(bytes), "\n", "")
			if len(actualAns) != len(expectedAns) {
				t.Error(f.Name(), fmt.Sprintf("answer length differs, expected %d but was %d", len(expectedAns), len(actualAns)))
				continue
			}
			errorsSb := strings.Builder{}
			for i := 0; i < len(expectedAns); i++ {
				if expectedAns[i] != actualAns[i] {
					errorsSb.WriteString(fmt.Sprintf("%s!=%s ", string(expectedAns[i]), string(actualAns[i])))
				}
			}
			if errorsSb.Len() != 0 {
				t.Log(f.Name(), actualAns)
				t.Error(f.Name(), errorsSb.String())
			}
		}
	}
}
