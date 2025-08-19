package main

import (
	"fmt"

	"github.com/metgag/mt-dua/submission"
)

func main() {
	// no. 1
	submission.GetPersonalInfo()

	fmt.Println()

	var uname string
	var pwd string
	fmt.Println("\tuser\t 'tatang'")
	fmt.Println("\tpassword 'root'")
	fmt.Print("username: ")
	fmt.Scan(&uname)

	fmt.Print("password: ")
	fmt.Scan(&pwd)

	// no. 2
	login, errr := submission.FakeLogin(uname, pwd)
	if errr != nil {
		fmt.Println(errr.Error())
	} else {
		fmt.Println(login)
	}

	fmt.Println()

	// no. 3
	submission.ArrOfPositive()

	fmt.Println()

	var currTemp float32
	var unitTemp string
	fmt.Print("Masukkan value temperature, co: 32.0: ")
	fmt.Scan(&currTemp)

	fmt.Print("Masukkan satuan temperature (C/Re/K/F): ")
	fmt.Scan(&unitTemp)

	// no. 4
	conversion, err := submission.TempConversion(currTemp, unitTemp)
	if err != nil {
		fmt.Println(err.Error())
	} else {
		fmt.Println(conversion)
	}

	// no. 5
	submission.SliceAppend()
}
