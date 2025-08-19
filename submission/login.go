package submission

import "errors"

type user struct {
	uname string
	pwd   string
}

func FakeLogin(uname string, pwd string) (string, error) {
	userData := user{
		uname: "tatang",
		pwd:   "root",
	}

	if uname != userData.uname {
		return "", errors.New("username tidak terdaptar")
	} else if pwd != userData.pwd {
		return "", errors.New("password tidak sesuai")
	} else {
		return "Berhasil login", nil
	}
}
