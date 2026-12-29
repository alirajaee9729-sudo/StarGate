package statusapi

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net"
	"net/http"

	"ovl-rebuilt-api/internal/allowlist"
	"ovl-rebuilt-api/internal/protocol"
)

// OperationHandler performs one decoded status operation. Concrete handlers
// are injected only after their side-effect contracts have been verified.
type OperationHandler interface {
	HandleStatus(http.ResponseWriter, *http.Request, protocol.ClientData)
}
type OperationHandlerFunc func(http.ResponseWriter, *http.Request, protocol.ClientData)

func (f OperationHandlerFunc) HandleStatus(w http.ResponseWriter, r *http.Request, d protocol.ClientData) {
	f(w, r, d)
}

type Router struct {
	Allowlist            *allowlist.Store
	Handlers             map[string]OperationHandler
	ShadowHandler        http.Handler
	UnifiedShadowHandler http.Handler
	NodeHealthHandler    http.Handler
}

var ErrRouterNotConfigured = errors.New("status router is not configured")

func (rt Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// Dedicated node health routes enforce pending-node identity, source CIDR,
	// Ed25519 and one-time Redis challenge checks in their handler.
	if r.URL.Path == "/internal/node/health/challenge" || r.URL.Path == "/internal/node/health/response" {
		if rt.NodeHealthHandler == nil {
			http.NotFound(w, r)
			return
		}
		rt.NodeHealthHandler.ServeHTTP(w, r)
		return
	}
	// The signed shadow endpoint applies its own per-node CIDR and Ed25519
	// checks. The legacy OpenVPN route retains the original global allowlist.
	if r.URL.Path == "/internal/unified/session-event" {
		if rt.UnifiedShadowHandler == nil {
			http.NotFound(w, r)
			return
		}
		rt.UnifiedShadowHandler.ServeHTTP(w, r)
		return
	}
	if r.URL.Path == "/internal/accounting/shadow" {
		if rt.ShadowHandler == nil {
			http.NotFound(w, r)
			return
		}
		rt.ShadowHandler.ServeHTTP(w, r)
		return
	}
	if rt.Allowlist == nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	host, _, splitErr := net.SplitHostPort(r.RemoteAddr)
	if splitErr != nil || net.ParseIP(host) == nil || !rt.Allowlist.Allowed(host) {
		log.Printf("statusapi: denied request from remote=%q path=%q", r.RemoteAddr, r.URL.Path)
		http.Error(w, "Access Denied!", http.StatusForbidden)
		return
	}
	if r.URL.Path != "/getstatusapi" {
		http.NotFound(w, r)
		return
	}
	defer r.Body.Close()
	// The deployed handler decodes one map and iterates it directly. Keep the
	// one-decode behavior and dispatch recognized operations as encountered;
	// an unknown key returns Invalid rule (earlier map entries may already
	// have executed, matching the legacy iteration semantics).
	var raw map[string]json.RawMessage
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	if err := decoder.Decode(&raw); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	// Existing OpenVPN scripts send a flat ClientData object with its
	// operation in the `rule` field. Newer callers may send the dispatcher
	// envelope keyed by operation name. Accept both wire shapes.
	if ruleRaw, ok := raw["rule"]; ok {
		var payload protocol.ClientData
		if err := json.Unmarshal(mustMarshalRaw(raw), &payload); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		var operation string
		if err := json.Unmarshal(ruleRaw, &operation); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		if _, err := protocol.ParseStatusOperation(operation); err != nil {
			http.Error(w, "Invalid rule", http.StatusBadRequest)
			return
		}
		handler := rt.Handlers[operation]
		if handler == nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		handler.HandleStatus(w, r, payload)
		return
	}
	if len(raw) > 3 {
		http.Error(w, "Invalid rule", http.StatusBadRequest)
		return
	}
	for key, value := range raw {
		var payload protocol.ClientData
		if err := json.Unmarshal(value, &payload); err != nil {
			http.Error(w, "Bad request", http.StatusBadRequest)
			return
		}
		if _, err := protocol.ParseStatusOperation(key); err != nil {
			http.Error(w, "Invalid rule", http.StatusBadRequest)
			return
		}
		handler := rt.Handlers[key]
		if handler == nil {
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
		handler.HandleStatus(w, r, payload)
	}
}

func mustMarshalRaw(raw map[string]json.RawMessage) []byte {
	b, _ := json.Marshal(raw)
	return b
}
