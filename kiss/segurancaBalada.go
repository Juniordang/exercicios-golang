package kiss

type Guest struct {
	Age       int64
	HasTicket bool
	InList    bool
	IsBanned  bool
}

func CanEnter(g Guest) (bool, string) {
	if g.IsBanned {
		return false, "Não Entra"
	}
	if g.Age < 18 {
		return false, "Não Entra"
	}

	if !g.HasTicket && !g.InList {
		return false, "Não Entra"
	}

	return true, "Bem-vindo"
}
