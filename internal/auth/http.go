package auth

import (
	"encoding/json"
	"net/http"
)

type RequestData struct {
	Rule     string `json:"rule"`
	Username string `json:"username"`
	Password string `json:"password"`
}
type HTTPHandler struct {
	Redis  RedisReader
	Policy AccountPolicy
}

// ServeHTTP reproduces the verified auth route envelope. The caller must wrap
// this handler in the dynamic allowlist middleware before exposing it.
func (h HTTPHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}
	if r.URL.Path != "/ovs_auth_user_pass" && r.URL.Path != "/authapi" {
		http.NotFound(w, r)
		return
	}
	defer r.Body.Close()
	var payload RequestData
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}
	if payload.Rule != "ovs_auth_user_pass" {
		http.Error(w, "Invalid rule", http.StatusBadRequest)
		return
	}
	status, body := AuthenticateWithPolicy(r.Context(), h.Redis, h.Policy, payload.Username, payload.Password)
	if status == http.StatusOK {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
		return
	}
	// The legacy denial and dependency-error branches use net/http.Error,
	// which sets text/plain and appends the terminating newline.
	http.Error(w, body, status)
}
