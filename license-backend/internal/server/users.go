package server

import (
	"encoding/json/v2"
	"net/http"
	"styx-backend/internal/service"
	"styx-backend/internal/utils"
)

func (s *Server) HandleRegister(w http.ResponseWriter, r *http.Request) {
	var req service.RegisterReq
	if err := json.UnmarshalRead(r.Body, &req); err != nil {
		utils.SendJSONError(w, http.StatusInternalServerError, "failed decoding json")
		return
	}

	id, err := s.internal.Register(req)
	if err != nil {
		utils.SendJSONError(w, http.StatusInternalServerError, "failed registering user")
		return
	}

	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, map[string]string{"account_id": id})

}
