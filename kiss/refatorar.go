package kiss

import "errors"

func Login(user string, pass string) (string, error) {
	var msg string
	var err error
	if user == "" {
		return "", errors.New("Usuário vazio")
	}

	if pass == "" {
		return "", errors.New("Senha vazia")
	}
	// Em login sempre queremos que os dois estejam corretos.
	if user != "admin" || pass != "123" {
		return "", errors.New("Senha Incorreta")
	}

	msg = "Logado com sucesso"
	err = nil

	// ou return "Logado com sucesso", nil
	return msg, err
}
