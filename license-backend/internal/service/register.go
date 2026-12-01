package service

import (
	"fmt"
	"styx-backend/internal/auth"
	"styx-backend/internal/db"
)

type Service struct {
	db   *db.DB
	auth *auth.Auth
}

func New(d *db.DB, a *auth.Auth) *Service {
	return &Service{db: d, auth: a}
}

type RegisterReq struct {
	User      string `json:"user"`
	Pass      string `json:"pass"`
	MachineId string `json:"machine_id"`
	LicenseId string `json:"license_id"`
	ProductID string `json:"product_id"`
	SerialId  string `json:"serial_id"`
	MetaHash  string `json:"meta_hash"`
	Salt      string `json:"salt"`
}

/*
 1. verify user/pass + if valid verify license is active, else return err
 2. verify is user registered, if not insert the new info, set IsRegistered to 1, grab uuid and return it back to user
 3. else if already registered verify machine count, if < 3 just insert entry
    else check if any machine NOT seen within ~15 days, if so remove stale insert new, else error

4. if all goes well generate a token valid for the users license time and return it back
*/
func (s *Service) Register(info RegisterReq) (string, string, error) {
	isValidCreds, IsRegistered, err := s.db.AuthenticateUser(info.User, info.Pass)
	if err != nil {
		return "", "", err
	}
	if !isValidCreds {
		return "", "", err
	}

	IsValidLicense, LicenseExpireData, err := s.db.VerifyLicense(info.User)
	if !IsValidLicense {
		return "", "", fmt.Errorf("invalid license")
	}

	if !IsRegistered {
		user_uuid, err := s.db.RegisterUserInsertFingerPrint(info.User, info.MachineId, info.LicenseId, info.ProductID, info.SerialId, info.MetaHash, info.Salt)
		if err != nil {
			return "", "", err
		}
		token, err := s.auth.GenerateToken(info.User, info.MachineId, info.LicenseId, info.ProductID, info.SerialId, info.Salt, info.MetaHash, LicenseExpireData)
		if err != nil {
			return "", "", fmt.Errorf("failed generating token")
		}
		return user_uuid, token, nil
	}

	user_uuid, err := s.db.RegisterNewMachine(info.User, info.MachineId, info.LicenseId, info.ProductID, info.SerialId, info.MetaHash, info.Salt)
	if err != nil {
		return "", "", err
	}

	token, err := s.auth.GenerateToken(info.User, info.MachineId, info.LicenseId, info.ProductID, info.SerialId, info.Salt, info.MetaHash, LicenseExpireData)
	if err != nil {
		return "", "", fmt.Errorf("failed generating token")
	}
	return user_uuid, token, nil
}
