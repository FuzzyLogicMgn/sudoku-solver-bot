apt-get update
apt-get install imagemagick
apt-get install graphviz

convert easy.png -density 300 -type Grayscale -threshold 50% -despeckle -fuzz 4% -trim +repage -fuzz 4% -trim +repage o1.png

convert input.jpg -trim output.jpg

tesseract output.png stdout -c tessedit_char_whitelist=0123456789 --psm 10

find -maxdepth 1 -name '*.png' -exec echo {} \; -exec tesseract {} stdout -c tessedit_char_whitelist=0123456789 --psm 10


docker run -d -it -v .:/go/src/github.com/FuzzyLogicMgn/sudoku-solver sudoku-solver /bin/sh

docker run -d -it sudoku-solver-alpine /bin/sh


docker run -d -it -v .:/root/go/src/github.com/FuzzyLogicMgn/sudoku-solver demisto/opencv:1.0.0.7028973 /bin/bash

docker run -d -it -v .:/root/go/src/github.com/FuzzyLogicMgn/sudoku-solver  /bin/sh


docker run -d -it -v .:/root/go/src/github.com/FuzzyLogicMgn/sudoku-solver python:3.13.13-alpine3.23 /bin/sh
apk add make cmake build-base
pip install opencv-python numpy
python sudoku_detector.py photo.jpg


go tool pprof --alloc_space mem.pprof

go run -tags matprofile . ../images/pic.jpg

go test -tags matprofile .