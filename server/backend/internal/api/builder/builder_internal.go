package builder

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"sync"
	"time"
)

type Builder struct {
	BackendURL  string
	BackendPort int
	JwtToken    string
	mu          sync.Mutex
}

type BuilderError struct {
	ErrorMsg string `json:"error"`
}

func NewBuilder(host, token string, port int) *Builder {
	return &Builder{BackendURL: host, BackendPort: port, JwtToken: token}
}

func (b *Builder) UpdateBackend(host string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.BackendURL = host
}

func (b *Builder) SendBuildRequest(info BuildReq) ([]byte, string, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	u, err := url.Parse(b.BackendURL)
	if err != nil {
		return nil, "", err
	}
	u.Path = "/rest/user/builder/generate"

	backend := u.String()

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	data, err := json.Marshal(info)
	if err != nil {
		return nil, "", err
	}

	req, err := http.NewRequest(http.MethodPost, backend, bytes.NewBuffer(data))
	if err != nil {
		return nil, "", err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		var e BuilderError
		if err := json.NewDecoder(req.Body).Decode(&e); err != nil {
			return nil, "", err
		}
		return nil, "", fmt.Errorf("%s", e.ErrorMsg)
	}
	var filename string
	if cd := resp.Header.Get("Content-Disposition"); cd != "" {
		_, params, err := mime.ParseMediaType(cd)
		if err == nil && params["filename"] != "" {
			filename = filepath.Base(params["filename"])
		}
	}

	output, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}

	return output, filename, nil

}
