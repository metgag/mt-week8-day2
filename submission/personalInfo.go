package submission

import (
	"fmt"
)

type school struct {
	name  string
	major string
}

type personalInfo struct {
	fname       string
	avatar      string
	email       string
	age         uint8
	phoneNumber string
	isMarried   bool
	listSchool  []school
}

func GetPersonalInfo() {
	sma := school{
		name:  "SMAN 1 Gunung Putri",
		major: "IPA",
	}

	kuliah := school{
		name:  "Universitas Gunung Putri",
		major: "Komunikasi",
	}

	var schools []school = []school{kuliah, sma}

	tatang := personalInfo{
		fname:       "Tatang Tangguh",
		avatar:      "tatang.jpg",
		email:       "tatang_tangguh@rocketmail.com",
		age:         28,
		phoneNumber: "08968899445",
		isMarried:   true,
		listSchool:  schools,
	}

	fmt.Println(tatang)
}
