package server

import (
	"encoding/json/v2"
	"net/http"
	"styx-backend/internal/service"
	"styx-backend/internal/utils"
)

func (s *Server) HandleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req service.CreateUserReq
	if err := json.UnmarshalRead(r.Body, &req); err != nil {
		utils.SendJSONError(w, http.StatusBadRequest, "invalid json")
		return
	}

	info, err := s.internal.AdminCreateUser(req)
	if err != nil {
		utils.SendJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, map[string]string{"username": info.UserName, "password": info.Password})
}
