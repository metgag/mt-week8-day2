package submission

import "fmt"

func ArrOfPositive() {
	var arrOfPositive [5]uint8 = [5]uint8{32, 12, 8, 24, 43}
	var arrToSlice []uint8 = arrOfPositive[:]

	var highest uint8 = arrToSlice[0]
	for i := range arrToSlice {
		if highest < arrToSlice[i] {
			highest = arrToSlice[i]
		}
	}

	fmt.Printf("bilangan terbesar dari Array adalah, %d\n", highest)
}
