package main

import (
	"bufio"
	"os"
	"reflect"
	"testing"
)

func TestBoxes(t *testing.T) {
	if len(squares) != 81 {
		t.Error("wrong number of squares", squares)
	}
	if len(allBoxes) != 9 {
		t.Error("wrong number of boxes", allBoxes)
	}
	if len(allUnits) != 27 {
		t.Error("wrong number of units", len(allUnits), allUnits)
	}
	sq := NewSquare("C2")
	if len(units[sq]) != 3 {
		t.Error("wrong number of containing units", len(units[sq]), units[sq])
	}
	if len(peers[sq]) != 20 {
		t.Error("wrong number of peers", len(peers[sq]), peers[sq])
	}
}

func TestParse(t *testing.T) {
	puzzles := []string{
		"4.....8.5.3..........7......2.....6.....8.4......1.......6.3.7.5..2.....1.4......",
		`
400000805
030000000
000700000
020000060
000080400
000010000
000603070
500200000
104000000`,
		`
4 . . |. . . |8 . 5 
. 3 . |. . . |. . . 
. . . |7 . . |. . . 
------+------+------
. 2 . |. . . |. 6 . 
. . . |. 8 . |4 . . 
. . . |. 1 . |. . . 
------+------+------
. . . |6 . 3 |. 7 . 
5 . . |2 . . |. . . 
1 . 4 |. . . |. . .`,
	}
	grids := []Grid{}
	for _, p := range puzzles {
		g, err := Parse(p)
		if err != nil {
			t.Error(err)
			t.FailNow()
		}
		grids = append(grids, g)
	}

	for i := 1; i < len(grids); i++ {
		g1 := grids[i-1]
		g2 := grids[i]
		if !reflect.DeepEqual(g1, g2) {
			t.Error("error on parse sudoku", "\n"+PrintSideBySide(g1, g2))
		}
	}
}

func TestParseError(t *testing.T) {
	errorLines := []string{
		"",
		"123",
		"123456789123456789123456789123456789123456789123456789123456789123456789123456789123456789123456789",
		"z................................................................................",
	}
	for _, line := range errorLines {
		_, err := Parse(line)
		if err == nil {
			t.Errorf("expected error on line '%s'", line)
		}
		t.Log(err)
	}
}

func TestSolveEasy(t *testing.T) {
	pic1 := "53..7.... 6..195... .98....6. 8...6...3 4..8.3..1 7...2...6 .6....28. ...419..5 ....8..79"
	g, err := Parse(pic1)
	if err != nil {
		t.Error(err)
		t.FailNow()
	}
	solution := solvePuzzle(g)
	if solution == nil {
		t.Error("cannot solve puzzle", g)
	} else {
		t.Log("\n" + PrintSideBySide(g, solution))
	}
}

func TestSolveHard(t *testing.T) {
	pic1 := "4.....8.5 .3....... ...7..... .2.....6. ....8.4.. ....1.... ...6.3.7. 5..2..... 1.4......"
	g, err := Parse(pic1)
	if err != nil {
		t.Error(err)
		t.FailNow()
	}

	solution := solvePuzzle(g)
	if solution == nil {
		t.Error("cannot solve puzzle", g)
	} else {
		t.Log("\n" + PrintSideBySide(g, solution))
	}
}

func TestSolveHardest(t *testing.T) {
	file, err := os.Open("./puzzles/hardest.txt")
	if err != nil {
		t.Error(err)
	}
	defer file.Close()
	sc := bufio.NewScanner(file)
	for sc.Scan() {
		g, err := Parse(sc.Text())
		if err != nil {
			t.Error(err)
			continue
		}
		solution := solvePuzzle(g)
		if solution == nil {
			t.Error("cannot solve puzzle", g)
		} else {
			t.Log("\n" + PrintSideBySide(g, solution))
		}
	}
}

func TestSolveUnsolvable(t *testing.T) {
	usolvablePuzzle := "999..24..72......9..4.........1.7..23.5...9...4...........8..7..17..........36.4."
	g, err := Parse(usolvablePuzzle)
	if err != nil {
		t.Error(err)
	}
	solution := solvePuzzle(g)
	if solution != nil {
		t.Error("cannot solve unsolvable puzzle", g)
	}
}

func TestCopyGrid(t *testing.T) {
	pic1 := "4.....8.5 .3....... ...7..... .2.....6. ....8.4.. ....1.... ...6.3.7. 5..2..... 1.4......"
	grid, err := Parse(pic1)
	if err != nil {
		t.Error(err)
		t.FailNow()
	}
	copy := grid.copy()
	sq := NewSquare("A1")
	copy[sq] = newDs(Digit("1"))
	if grid[sq].value() != Digit("4") || copy[sq].value() != Digit("1") {
		t.Error("error on copy grid", "\n"+PrintSideBySide(grid, copy))
	}
}
