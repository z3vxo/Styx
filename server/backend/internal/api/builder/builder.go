package builder

import (
	"encoding/json"
	"net/http"
	authmgr "styx/internal/auth"
	"styx/internal/db"

	"github.com/go-chi/chi"
)

type API struct {
	db         *db.DB
	auth       *authmgr.Auth
	BuilderInt *Builder
}

func New(database *db.DB, authService *authmgr.Auth, backendHost, backendToken string, backendPort int) *API {
	return &API{db: database, auth: authService, BuilderInt: NewBuilder(backendHost, backendToken, backendPort)}
}

func (a *API) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/build", a.Build)
	r.Get("/list/{campaignID}", a.ListBuilds)
	r.Post("/settings/backend", a.UpdateBackend)

	return r
}

type BuildReq struct {
	CampaingID string   `json:"campaign_id"`
	OutputType int      `json:"output_type"`
	OutputName string   `json:"output_name"`
	Domain     string   `json:"domain"`
	Port       int      `json:"port"`
	IsHttps    int      `json:"is_https"`
	Paths      []string `json:"http_paths"`
}

func (a *API) Build(w http.ResponseWriter, r *http.Request) {
	var req BuildReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed decoding json"})
		return
	}

	paths, err := a.db.GetPaths(req.CampaingID)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed getting paths"})
		return
	}

	if len(paths) == 0 {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "No http paths found for given campaingID"})
		return
	}
	req.Paths = paths

	content, filename, err := a.BuilderInt.SendBuildRequest(req)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed building"})
		return
	}

	size := len(content)
	if err := a.db.InsertNewBuildInfo(req.CampaingID, filename, size); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed inserting into db"})
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", "attachment; filename="+filename)
	w.WriteHeader(http.StatusOK)
	w.Write(content)

}

type UpdateBackendReq struct {
	Host string `json:"host"`
}

func (a *API) UpdateBackend(w http.ResponseWriter, r *http.Request) {
	var req UpdateBackendReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid json body"})
		return
	}

	a.BuilderInt.UpdateBackend(req.Host)

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (a *API) ListBuilds(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "campaignID")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "missing campaingID"})
	}
	builds, err := a.db.ListBuilds(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed listing builds"})
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(builds)
}
