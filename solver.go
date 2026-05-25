package main

func constrain(grid Grid) Grid {
	result := NewGrid()
	for s := range grid {
		if grid[s].len() == 1 {
			fill(result, s, grid[s].value())
		}
	}
	return result
}

func fill(grid Grid, s Square, d Digit) Grid {
	if grid[s].len() == 1 && grid[s].value() == d {
		return grid
	}
	for _, d2 := range digits {
		d2 := Digit(d2)
		if d2 != d {
			if eliminate(grid, s, d2) == nil {
				return nil
			}
		}
	}
	return grid
}

func eliminate(grid Grid, s Square, d Digit) Grid {
	if grid == nil {
		return nil
	}
	if !grid[s].has(d) {
		return grid
	}
	grid[s].remove(d)
	if grid[s].len() == 0 {
		return nil
	} else if grid[s].len() == 1 {
		d2 := grid[s].value()
		for _, p := range peers[s] {
			if eliminate(grid, p, d2) == nil {
				return nil
			}
		}
	}
	for _, u := range units[s] {
		var dPlaces []Square
		for p := range u {
			if grid[p].has(d) {
				dPlaces = append(dPlaces, p)
			}
		}
		if len(dPlaces) == 0 || (len(dPlaces) == 1 && fill(grid, dPlaces[0], d) == nil) {
			return nil
		}
	}
	return grid
}

func solvePuzzle(grid Grid) Grid {
	solution := search(constrain(grid))
	if isSolution(solution, grid) {
		return solution
	}
	return nil
}

func search(grid Grid) Grid {
	if grid == nil {
		return nil
	}
	ok, minSq := findSquareWithMinOptions(grid)
	if !ok {
		return grid
	}

	for _, d := range grid[minSq].values() {
		copy := grid.copy()
		if solution := search(fill(copy, minSq, d)); solution != nil {
			return solution
		}
	}
	return nil
}

func findSquareWithMinOptions(grid Grid) (bool, Square) {
	var minSq Square = squareNotFound
	for sq := range grid {
		if 1 < grid[sq].len() {
			if minSq == squareNotFound || grid[sq].len() < grid[minSq].len() {
				minSq = sq
			}
		}
	}
	return minSq != squareNotFound, minSq
}
