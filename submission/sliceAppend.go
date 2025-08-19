package submission

import "fmt"

func SliceAppend() {
	var mySlice []int8 = []int8{50, 75, 66, 20, 32, 90}
	mySlice = append(mySlice[:3], append([]int8{88}, mySlice[3:]...)...)

	fmt.Println(mySlice)
}
