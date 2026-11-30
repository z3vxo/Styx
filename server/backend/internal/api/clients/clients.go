package clients

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	authmgr "styx/internal/auth"
	"styx/internal/db"
	"styx/internal/packager"

	"github.com/go-chi/chi"
)

type API struct {
	db   *db.DB
	auth *authmgr.Auth
}

func New(database *db.DB, a *authmgr.Auth) *API {
	return &API{db: database, auth: a}
}

func (a *API) Routes() chi.Router {
	r := chi.NewRouter()
	r.Use(a.auth.AuthWare())
	r.Get("/list/{id}", a.ListClients)
	r.Get("/info/{client_id}", a.GetClientInfo)
	r.Post("/delete", a.DeleteClient)
	return r
}

func ToInt32(raw string) (int32, error) {
	id, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || id < 0 {
		return 0, errors.New("invalid client id")
	}
	return int32(id), nil
}

type DeleteClientReq struct {
	ClientID   int32  `json:"client_id"`
	CampaignID string `json:"campaign_id"`
	ExitMethod string `json:"exit_method"`
}

func (a *API) DeleteClient(w http.ResponseWriter, r *http.Request) {
	var req DeleteClientReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed decoding json"})
		return
	}
	if req.ClientID == 0 {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid id"})
		return
	}
	if req.CampaignID == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "campaign_id is required"})
		return
	}

	var exitType int32
	switch strings.ToLower(req.ExitMethod) {
	case "process":
		exitType = packager.EXIT_PROCESS
	case "thread":
		exitType = packager.EXIT_THREAD
	default:
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "exit_method must be thread or process"})
		return
	}

	taskReq := db.NewTaskReq{
		ClientID:   req.ClientID,
		CampaignID: req.CampaignID,
		Kind:       "exit-agent",
		Code:       &exitType,
	}
	taskID, err := a.db.InsertTask(taskReq)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed creating exit task"})
		return
	}

	if err := a.db.DeleteClient(req.ClientID); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed deleting client from db"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]int32{"task_id": taskID})
}

func (a *API) ListClients(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "id must be present in url"})
		return
	}

	clients, err := a.db.ListClients(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed listing clients"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(clients)
}

func (a *API) GetClientInfo(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "client_id")
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "id must be present in url"})
		return
	}

	clientID, err := ToInt32(id)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "invalid client_id"})
		return
	}

	info, err := a.db.GetClientInfo(clientID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			w.WriteHeader(http.StatusNotFound)
			json.NewEncoder(w).Encode(map[string]string{"error": "client not found for given ID"})
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "failed looking up client info"})
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(&info)
	return

}
