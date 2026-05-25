.PHONY: image
image:	
	docker build -t sudoku-solver:final -f Dockerfile .

.PHONY: solve
solve:
	docker run -it --rm -v ./puzzles:/sudoku-app/puzzles sudoku-solver:final ./sudoku-solver ./puzzles/hardest.txt

.PHONY: image-dev
image-dev:
	docker build -t sudoku-solver:dev -f Dockerfile.dev .

.PHONY: dev
dev:
	docker run -d -it -p 8080:8080 -v .:/root/go/src/github.com/FuzzyLogicMgn/sudoku-solver sudoku-solver:dev /bin/sh


.PHONY: build
build:
	go build -ldflags='-s -w -extldflags "-static"' -o sudoku-solver .


.PHONY: cpu
cpu: build
	./sudoku-solver --cpuprofile cpuprof.prof images

.PHONY: pprof
prof:
	go tool pprof sudoku-solver cpu.prof

.PHONY: svg
svg:
	go tool pprof -svg sudoku-solver cpu.prof


.PHONY: test
test:
	go test -tags matprofile ./...	

.PHONY: bench
bench:
	go test -bench .