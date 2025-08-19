package submission

import (
	"errors"
	"fmt"
	"strings"
)

func TempConversion(tempValue float32, unit string) (string, error) {
	// error jika tipe data `unit` bukan berupa string
	if fmt.Sprintf("%T", unit) != "string" {
		return "", errors.New("input unit temperature harus salah satu dari, C, Re, K, F")
	}

	unit = strings.ToUpper(unit)
	// error jika `unit` tidak bernilai C/Re/K/F
	if unit != "C" && unit != "RE" && unit != "K" && unit != "F" {
		return "", errors.New("input unit temperature tidak sesuai, masukkan C/Re/K/F")
	}

	var result string = ""

	deggScale := map[string]float32{
		"C": 5, "RE": 4, "K": 5, "F": 9,
	}

	var unitScale []string
	for i := range deggScale {
		unitScale = append(unitScale, i)
	}

	fmt.Printf("\nSuhu awal, %.1f°%s\n", tempValue, unit)
	if unit == "K" {
		tempValue -= 273
	}
	if unit == "F" {
		tempValue -= 32
	}

	for i := range unitScale {
		if unitScale[i] == unit {
			continue
		}

		// fmt.Println(deggScale[unit])
		var foo float32 = (deggScale[unitScale[i]] / deggScale[unit]) * tempValue

		if unitScale[i] == "K" {
			foo += 273
		}
		if unitScale[i] == "F" {
			foo += 32
		}

		result += fmt.Sprintf("Suhu dalam %s yaitu, %.1f°%s\n", unitScale[i], foo, unitScale[i])
	}

	return result, nil
	// fmt.Println(deggScale["C"])
}
