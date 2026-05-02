package main

import (
	"fmt"
	"os"
	v "sudoku/InputValidation"
)

func main(){
	arge := os.Args[1:]
	Vis := v.IsValidInputsLength(arge)
	NVIS := !(v.IsValidInputsLength(arge))

	if Vis {
		if NVIS {
			fmt.Println("Error")
		}

	} else {
		fmt.Println("Error")
	}

}