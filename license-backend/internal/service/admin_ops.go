package service

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"styx-backend/internal/db"
	"time"

	"github.com/google/uuid"
)

type CreateUserReq struct {
	PlanType string `json:"plan_type"`
}

type NewUserInfo struct {
	UserName string `json:"username"`
	Password string `json:"password"`
}

var PlanTypes = map[string]time.Duration{
	"30-days": 30 * 24 * time.Hour,
}

const (
	UserChar = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUWXYZ0123456789_"
	PassChar = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUWXYZ0123456789!@#$%^&*()-_=+"
)

func randLenght(min, max int) (int, error) {
	diff := big.NewInt(int64(max - min + 1))
	n, err := rand.Int(rand.Reader, diff)
	if err != nil {
		return 0, fmt.Errorf("failed random")
	}
	return int(n.Int64()) + min, nil
}

func GenString(length int, charset string) (string, error) {
	res := make([]byte, length)
	charLen := big.NewInt(int64(len(charset)))

	for i := 0; i < length; i++ {
		num, err := rand.Int(rand.Reader, charLen)
		if err != nil {
			return "", fmt.Errorf("failed random")
		}
		res[i] = charset[num.Int64()]
	}
	return string(res), nil
}

func GenSalt() (string, error) {
	salt := make([]byte, 32)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("failed random")
	}
	return hex.EncodeToString(salt), nil
}

func GenerateNeeded() (db.InsertInfo, error) {
	userLen, err := randLenght(15, 20)
	if err != nil {
		return db.InsertInfo{}, err
	}

	passLen, err := randLenght(15, 20)
	if err != nil {
		return db.InsertInfo{}, err
	}

	username, err := GenString(userLen, UserChar)
	if err != nil {
		return db.InsertInfo{}, err
	}
	password, err := GenString(passLen, PassChar)
	if err != nil {
		return db.InsertInfo{}, err
	}

	id, err := uuid.NewV7()
	if err != nil {
		return db.InsertInfo{}, fmt.Errorf("generate user uuid: %w", err)
	}
	salt, err := GenSalt()
	if err != nil {
		return db.InsertInfo{}, err
	}

	return db.InsertInfo{User: username, Pass: password, Uuid: id.String(), Salt: salt}, nil
}

/*
1. validate plan type
2. generate random user + password + salt + user_uuid
3. store into users table + license table
*/
func (s *Service) AdminCreateUser(info CreateUserReq) (NewUserInfo, error) {
	planTime, ok := PlanTypes[info.PlanType]
	if !ok {
		return NewUserInfo{}, fmt.Errorf("invalid plan type")
	}

	UserInfo, err := GenerateNeeded()
	if err != nil {
		return NewUserInfo{}, err
	}
	expires := time.Now().Add(planTime).Unix()
	UserInfo.Expires = expires
	UserInfo.Started = time.Now().Unix()
	UserInfo.PlanName = info.PlanType

	if err := s.db.InsertNewSignedUpUser(UserInfo); err != nil {
		return NewUserInfo{}, err
	}

	return NewUserInfo{UserName: UserInfo.User, Password: UserInfo.Pass}, nil
}
