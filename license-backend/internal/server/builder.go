package server

import (
	"encoding/json/v2"
	"net/http"
	"styx-backend/internal/service"
	"styx-backend/internal/utils"
)

var OutputToExtension = map[int]string{
	1: "vbs", // vbs output
	2: "zip", // sideload output
	3: "hta", // hta output
	4: "js",  // js output
	5: "exe", // exe output
}

func (s *Server) HandleBuilder(w http.ResponseWriter, r *http.Request) {
	var req service.BuildReq
	if err := json.UnmarshalRead(r.Body, &req); err != nil {
		utils.SendJSONError(w, http.StatusBadRequest, "json decode fail")
		return
	}
	if req.OutputType != 5 {
		utils.SendJSONError(w, http.StatusNotImplemented, "only exe for now - dev")
		return
	}

	if req.OutputName == "" {
		req.OutputName = "kratos"
	}
	if req.Domain == "" || req.Port == 0 || len(req.Paths) == 0 {
		utils.SendJSONError(w, http.StatusBadRequest, "invalid http config")
		return
	}

	extension, ok := OutputToExtension[req.OutputType]
	if !ok {
		utils.SendJSONError(w, http.StatusBadRequest, "unknown output type")
		return
	}

	data, err := s.internal.Build(req, extension)
	if err != nil {
		utils.SendJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	name := req.OutputName + "." + extension
	w.Header().Set("Content-Disposition", "attachment; filename="+name)
	w.WriteHeader(http.StatusOK)
	w.Write(data)
}
