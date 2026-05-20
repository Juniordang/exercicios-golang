package kiss

import (
	"errors"
)

func Validar(id int) error {
	if id > 0 {
		if id < 1000 {
			return nil
		} else {
			return errors.New("muito alto")
		}
	} else {
		return errors.New("muito baixo")
	}
}

func Validar2(id int) error {
	if id < 0 {
		return errors.New("Muito baixo")
	}
	if id > 1000 {
		return errors.New("Muito alto")
	}
	return nil
}
