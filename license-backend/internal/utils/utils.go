package utils

import (
	"encoding/json/v2"
	"net/http"
)

func SendJSONError(w http.ResponseWriter, code int, message string) {
	w.WriteHeader(code)
	json.MarshalWrite(w, map[string]string{"error": message})
}
