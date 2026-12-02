package auth

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Auth struct {
	JwtSecret []byte
}

func New() *Auth {
	return &Auth{JwtSecret: []byte("password-dev123")}
}

type Claims struct {
	UserUUID  string `json:"user_uuid"`
	Pass      string `json:"pass"`
	MachineId string `json:"machine_id"`
	LicenseId string `json:"license_id"`
	ProductID string `json:"product_id"`
	SerialId  string `json:"serial_id"`
	MetaHash  string `json:"meta_hash"`
	Salt      string `json:"salt"`
	IsAdmin   bool   `json:"is_admin"`

	jwt.RegisteredClaims
}

func (a *Auth) GenerateAdminToken(userUUID string) (string, error) {
	now := time.Now()
	claims := Claims{
		UserUUID: userUUID,
		IsAdmin:  true,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "styx",
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * 24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(a.JwtSecret)

}

func (a *Auth) GenerateUserToken(userUUID, machine, license, product, serial, salt, meta string, expiresAt int64) (string, error) {
	now := time.Now()
	claims := Claims{
		UserUUID:  userUUID,
		MachineId: machine,
		LicenseId: license,
		ProductID: product,
		SerialId:  serial,
		Salt:      salt,
		MetaHash:  meta,
		IsAdmin:   false,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "styx",
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(time.Unix(expiresAt, 0)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(a.JwtSecret)

}
