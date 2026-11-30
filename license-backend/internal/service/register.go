package service

import "styx-backend/internal/db"

type Service struct {
	db *db.DB
}

func New(d *db.DB) *Service {
	return &Service{db: d}
}

type RegisterReq struct {
	User      string `json:"user"`
	Pass      string `json:"pass"`
	MachineId string `json:"machine_id"`
	LicenseId string `json:"license_id"`
	ProductID string `json:"product_id"`
	SerialId  string `json:"serial_id"`
	Salt      string `json:"salt"`
}

func (s *Service) Register(info RegisterReq) (string, error) {
	return "", nil
}
