package Validation

func IsValidInputsLength(inputs []string) bool{
	in := len(inputs) != 9
	if in {
		return false
	}

	on := len(inputs)
	for i := 0; i < on ; i++{
		at := len(inputs[i]) != 9
		if at {
			return false
		}
	}
	return true
}

func IsValidInputsvalues(inputs []string) bool{
	in := len(inputs)
	for i := 0 ; i < in ; i++ {
		on := len(inputs[i])
		for j := 0 ; j < on ; j++ {
			noZero := !((inputs[i][j] > '0' && inputs[i][j] <= '9') || inputs[i][j]== '.')
			if noZero {
				return false
			}
		}
	}
	return true
}