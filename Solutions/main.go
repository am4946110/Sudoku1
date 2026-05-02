package solution

func isValid(values []string, row, col int, val rune) bool {
	for c := 0 ; c < 9; c++{
		if rune(values[row][c]) == val {
			return false
		}
	}

	for r := 0; r < 9 ; r++{
		if rune(values[r][col]) == val{
			return false
		}
	}

	startRow := (row / 3) * 3
	startcol := (col / 3) * 3

	for r := startRow; r < startRow+3 ; r++{
		for c := startcol; c < startcol+3; c++{
			if rune(values[r][c]) == val{
				return false
			}
		}
	}

	return true
}


