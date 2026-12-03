package server

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"styx-backend/internal/service"
	"styx-backend/internal/utils"
)

func (s *Server) HandleRegister(w http.ResponseWriter, r *http.Request) {
	var req service.RegisterReq
	if err := json.UnmarshalRead(r.Body, &req); err != nil {
		fmt.Println(err.Error())
		utils.SendJSONError(w, http.StatusInternalServerError, "failed decoding json")
		return
	}

	id, token, err := s.internal.Register(req)
	if err != nil {
		fmt.Println(err.Error())
		utils.SendJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, map[string]string{"account_id": id, "token": token})

}

func (s *Server) HandleLogin(w http.ResponseWriter, r *http.Request) {
	var req service.LoginReq
	if err := json.UnmarshalRead(r.Body, &req); err != nil {
		utils.SendJSONError(w, http.StatusInternalServerError, "failed decoding json")
		return
	}

	token, err := s.internal.Login(req)
	if err != nil {
		utils.SendJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.WriteHeader(http.StatusOK)
	json.MarshalWrite(w, map[string]string{"token": token})
}
