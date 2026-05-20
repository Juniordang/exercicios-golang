package kiss

import (
	"errors"
	"fmt"
)

type UserProfile struct {
	Name   string
	Email  string
	Points int64
}

func GetFullUserProfile(userID int64) UserProfile {
	var finalProfile UserProfile

	profileDb, err := searchDB(userID)
	if err != nil {
		fmt.Println("Erro: ", err)
	} else {
		finalProfile.Name = profileDb.Name
		finalProfile.Email = profileDb.Email
	}

	profileCache, err := searchCache(0)
	if err == nil {
		fmt.Println("Erro: ", err)
	} else {
		finalProfile.Points = profileCache.Points
	}

	profileAPI, err := searchAPI(userID)
	if err != nil {
		fmt.Println("Erro: ", err)
	} else {
		finalProfile.Name = profileAPI.Name
	}

	return finalProfile
}

func searchCache(userID int64) (UserProfile, error) {
	if userID < 0 {
		return UserProfile{}, errors.New("erro encontrado")
	}

	return UserProfile{
		Name:   "teste",
		Email:  "teste@teste.teste",
		Points: userID,
	}, nil

}

func searchDB(userID int64) (UserProfile, error) {
	if userID < 0 {
		return UserProfile{}, errors.New("erro encontrado")
	}

	return UserProfile{
		Name:   "teste2",
		Email:  "teste22@teste22.teste22",
		Points: userID,
	}, nil

}

func searchAPI(userID int64) (UserProfile, error) {
	if userID < 0 {
		return UserProfile{}, errors.New("erro encontrado")
	}

	return UserProfile{
		Name:   "teste323",
		Email:  "teste2234@teste22.teste22",
		Points: userID,
	}, nil

}
