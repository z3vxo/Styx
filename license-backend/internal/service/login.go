package service

import (
	"fmt"
)

type LoginReq struct {
	User string `json:"username"`
	Pass string `json:"password"`
}

/*
only used for admin login, normal users only register -> use that token -> refresh when expired
*/
func (s *Service) Login(info LoginReq) (string, error) {
	isValidCreds, err := s.db.AuthenticateAdminUser(info.User, info.Pass)
	if err != nil {
		return "", err
	}

	if !isValidCreds {
		return "", fmt.Errorf("invalid credentials")
	}

	uuid, err := s.db.GetUUID(info.User)

	token, err := s.auth.GenerateAdminToken(uuid)

	return token, nil
}
