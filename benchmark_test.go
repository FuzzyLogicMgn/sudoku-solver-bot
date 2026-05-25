package main

import (
	"bufio"
	"os"
	"testing"
)

var puzzlesPath = "puzzles/sudoku10k.txt"
var puzzles []string

func initPuzzles() {
	puzzleFile, err := os.Open(puzzlesPath)
	if err != nil {
		panic(err)
	}
	defer puzzleFile.Close()

	sc := bufio.NewScanner(puzzleFile)
	for sc.Scan() {
		sudokuLine := sc.Text()
		puzzles = append(puzzles, sudokuLine)
	}
}

func BenchmarkSolve(b *testing.B) {
	initPuzzles()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sodukuLine := puzzles[i%len(puzzles)]
		_, _, err := solveSudoku(sodukuLine)
		if err != nil {
			b.Error(err)
		}
	}
}
