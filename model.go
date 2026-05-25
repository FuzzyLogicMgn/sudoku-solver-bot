package main

import (
	"fmt"
	"strconv"
	"strings"
)

// https://github.com/norvig/pytudes/blob/main/ipynb/Sudoku.ipynb

type Digit string

func (d Digit) int() int {
	val, _ := strconv.Atoi(string(d))
	return val
}

type Square byte

var squareNotFound = Square(255)

func NewSquare(str string) Square {
	row := strings.IndexRune(rows, rune(str[0]))
	col := strings.IndexRune(digits, rune(str[1]))
	return Square(row*9 + col)
}

type Unit map[Square]struct{}
type IDigitSet interface {
	has(Digit) bool
	remove(Digit)
	len() int
	value() Digit
	values() []Digit
	copy() IDigitSet
	fmt.Stringer
}

const digits = "123456789"
const cols = digits
const rows = "ABCDEFGHI"

var squares = cross(rows, digits)
var allBoxes = crossUnits([]string{"ABC", "DEF", "GHI"}, []string{"123", "456", "789"})

var allUnits = concat(crossUnits([]string{rows}, toCharArray(cols)), crossUnits(toCharArray(rows), []string{cols}), allBoxes)
var units = squareToUnits(squares)
var peers = getPeers(squares)

func cross(a, b string) []Square {
	var res []Square
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			res = append(res, NewSquare(string(a[i])+string(b[j])))
		}
	}
	return res
}

func toCharArray(str string) []string {
	return strings.Split(str, "")
}

func crossUnits(a, b []string) []Unit {
	var res []Unit
	for _, row := range a {
		for _, col := range b {
			u := make(map[Square]struct{}, 0)
			for _, sq := range cross(row, col) {
				u[sq] = struct{}{}
			}
			res = append(res, u)
		}
	}
	return res
}

func squareToUnits(squares []Square) map[Square][]Unit {
	res := make(map[Square][]Unit)
	for _, sq := range squares {
		for _, u := range allUnits {
			if _, ok := u[sq]; ok {
				res[sq] = append(res[sq], u)
			}
		}
	}
	return res
}

func getPeers(squares []Square) map[Square][]Square {
	res := make(map[Square][]Square)
	for _, sq := range squares {
		for _, u := range units[sq] {
			for peer := range u {
				if sq != peer && !contains(res[sq], peer) {
					res[sq] = append(res[sq], peer)
				}
			}
		}
	}
	return res
}

func concat(a []Unit, other ...[]Unit) []Unit {
	res := append([]Unit{}, a...)
	for _, b := range other {
		res = append(res, b...)
	}
	return res
}

func contains(squares []Square, sq Square) bool {
	for _, it := range squares {
		if it == sq {
			return true
		}
	}
	return false
}

type DSArray struct {
	// false - yes, true - no
	digits [9]bool
}

func newDs(d Digit) IDigitSet {
	var res DSArray
	for _, d2 := range digits {
		d2 := Digit(d2)
		if d != d2 {
			res.remove(d2)
		}
	}
	return &res
}

func newDsEmpty() IDigitSet {
	return &DSArray{}
}

func (ds *DSArray) has(d Digit) bool {
	return !ds.digits[d.int()-1]
}
func (ds *DSArray) remove(d Digit) {
	ds.digits[d.int()-1] = true
}
func (ds *DSArray) len() int {
	len := 0
	for i := 0; i < 9; i++ {
		if !ds.digits[i] {
			len++
		}
	}
	return len
}

func (ds *DSArray) value() Digit {
	for i := 0; i < 9; i++ {
		if !ds.digits[i] {
			return Digit(strconv.Itoa(i + 1))
		}
	}
	panic("cannot find digit")
}

func (ds *DSArray) values() []Digit {
	var vals []Digit
	for i := 0; i < 9; i++ {
		if !ds.digits[i] {
			vals = append(vals, Digit(strconv.Itoa(i+1)))

		}
	}
	return vals
}

func (ds *DSArray) copy() IDigitSet {
	return &DSArray{
		digits: ds.digits,
	}
}

func (ds *DSArray) String() string {
	if ds.len() == 1 {
		return string(ds.value())
	}
	if *debug {
		sb := strings.Builder{}
		sb.WriteString("{")
		for i := 0; i < 9; i++ {
			if !ds.digits[i] {
				sb.WriteString(strconv.Itoa(i + 1))
			}
		}
		sb.WriteString("}")
		return sb.String()
	}
	return "."
}

type Grid map[Square]IDigitSet

func at(i, j int) Square {
	row := string(rows[i])
	return NewSquare(row + strconv.Itoa(j+1))
}

// Allow a string of characters with 1-9 indicating a digit, and a 0 or period specifying an empty square. All other characters are ignored (including spaces, newlines, dashes, and bars).
func Parse(sudokuLine string) (Grid, error) {
	res := make(map[Square]IDigitSet)
	filteredLine := strings.Builder{}
	for i := 0; i < len(sudokuLine); i++ {
		ch := sudokuLine[i]
		if ch == '.' || ('0' <= ch && ch <= '9') {
			filteredLine.WriteByte(ch)
		}
	}

	sudokuLine = filteredLine.String()
	if len(sudokuLine) != 81 {
		return nil, fmt.Errorf("error on parse sudoku, expected 81 characters, but was %d: %s", len(sudokuLine), sudokuLine)
	}
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			sq := at(i, j)
			d := rune(sudokuLine[i*9+j])
			if d == '.' || d == '0' {
				res[sq] = newDsEmpty()
			} else if isSudokuDigit(d) {
				res[sq] = newDs(Digit(d))
			} else {
				return nil, fmt.Errorf("error on parse sudoku, unsupported character '%s'", string(d))
			}
		}
	}
	return res, nil
}

func isSudokuDigit(d rune) bool {
	return '0' < d && d <= '9'
}

func NewGrid() Grid {
	result := make(map[Square]IDigitSet)
	for _, sq := range squares {
		result[sq] = newDsEmpty()
	}
	return result
}

func (game Grid) copy() Grid {
	copy := make(map[Square]IDigitSet)
	for sq, ds := range game {
		copy[sq] = ds.copy()
	}
	return copy
}

func (game Grid) String() string {
	sb := strings.Builder{}
	for row := 0; row < 9; row++ {
		if 0 < row && row%3 == 0 {
			sb.WriteString("─────┼─────┼─────\n")
		}
		for col := 0; col < 9; col++ {
			if 0 < col {
				if col%3 == 0 {
					sb.WriteRune('│')
				} else {
					sb.WriteRune(' ')
				}
			}
			sb.WriteString(game[at(row, col)].String())
		}
		sb.WriteRune('\n')
	}
	return sb.String()
}

func (game Grid) SudokuLine() string {
	sb := strings.Builder{}
	for row := 0; row < 9; row++ {
		for col := 0; col < 9; col++ {
			sb.WriteString(game[at(row, col)].String())
		}
	}
	return sb.String()
}

func isSolution(solution Grid, puzzle Grid) bool {
	if solution == nil || puzzle == nil {
		return false
	}
	for sq := range puzzle {
		if puzzle[sq].len() == 1 {
			if solution[sq].len() != 1 || puzzle[sq].value() != solution[sq].value() {
				return false
			}
		}
	}

	for _, u := range allUnits {
		ds := newDsEmpty()
		for sq := range u {
			ds.remove(solution[sq].value())
		}
		if ds.len() != 0 {
			return false
		}
	}
	return true
}
