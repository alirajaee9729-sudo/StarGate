package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ovl-rebuilt-api/internal/accounting"
	"ovl-rebuilt-api/internal/allowlist"
	"ovl-rebuilt-api/internal/appconfig"
	"ovl-rebuilt-api/internal/nodeenrollment"
	"ovl-rebuilt-api/internal/protocol"
	"ovl-rebuilt-api/internal/shadowapi"
	"ovl-rebuilt-api/internal/statusapi"
	"ovl-rebuilt-api/internal/statusdb"
	"ovl-rebuilt-api/internal/unifiedsession"
	"ovl-rebuilt-api/internal/unifiedshadowapi"

	"database/sql"
	redis "github.com/go-redis/redis/v8"
	_ "github.com/go-sql-driver/mysql"
)

type operationHandler struct {
	connect    statusdb.ConnectService
	disconnect statusdb.DisconnectService
	kind       string
}

func (h operationHandler) HandleStatus(w http.ResponseWriter, r *http.Request, data protocol.ClientData) {
	ctx := r.Context()
	switch h.kind {
	case protocol.OperationUpClient, protocol.OperationUpClientRadius:
		err := h.connect.Handle(ctx, statusdb.ConnectRequestFromWire(data))
		if err != nil {
			writeOperationError(w, err)
			return
		}
		_, _ = w.Write([]byte("success"))
	case protocol.OperationDownClient:
		now := time.Now().Unix()
		err := h.disconnect.Handle(ctx, statusdb.DisconnectRequestFromWire(data, now, now))
		if err != nil {
			writeOperationError(w, err)
			return
		}
		_, _ = w.Write([]byte("success"))
	}
}

func writeOperationError(w http.ResponseWriter, err error) {
	// The legacy dispatcher returns HTTP 500 for every operation-handler
	// error. Keep that status contract while mapping internal failures to
	// stable, non-sensitive response text rather than exposing dependency data.
	body := "Internal Server Error"
	switch {
	case errors.Is(err, statusdb.ErrConnectUserMissing):
		body = "connect user mapping not found"
	case errors.Is(err, statusdb.ErrDuplicateLimitMissing):
		body = "connect duplication limit not found"
	case errors.Is(err, statusdb.ErrDuplicateLimitReached):
		body = "connect duplication limit reached"
	case errors.Is(err, statusdb.ErrDisconnectUserMissing):
		body = "disconnect user mapping not found"
	}
	http.Error(w, body, http.StatusInternalServerError)
}

func main() {
	stop, stopCancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stopCancel()
	cfg, err := appconfig.Load(os.Getenv)
	if err != nil {
		log.Fatal("statusapi: invalid runtime configuration")
	}
	if err := cfg.RequireMySQL(); err != nil {
		log.Fatal("statusapi: MySQL configuration is required")
	}
	store, err := allowlist.Start(stop, cfg.AllowlistPath, time.Second)
	if err != nil {
		log.Fatal("statusapi: allowlist initialization failed")
	}

	rdb := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword, DB: cfg.RedisDB})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	if err := rdb.Ping(ctx).Err(); err != nil {
		cancel()
		log.Fatal("statusapi: Redis connection failed")
	}
	cancel()

	db, err := sql.Open("mysql", cfg.MySQLDSN)
	if err != nil {
		log.Fatal("statusapi: MySQL initialization failed")
	}
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	if err := db.PingContext(ctx); err != nil {
		cancel()
		log.Fatal("statusapi: MySQL connection failed")
	}
	cancel()

	adapter := statusdb.RedisClientAdapter{Client: rdb}
	connect := statusdb.ConnectService{Redis: adapter}
	disconnect := statusdb.DisconnectService{Redis: adapter, SQL: statusdb.SQLStore{DB: db}}
	shadowHandler := shadowapi.Handler{
		Nodes:  shadowapi.SQLNodeLookup{DB: db},
		Nonces: shadowapi.RedisNonceStore{Client: rdb},
		Store:  accounting.SQLStore{DB: db},
	}
	unifiedShadowHandler := unifiedshadowapi.Handler{
		Nodes:  unifiedshadowapi.SQLNodeLookup{DB: db},
		Users:  unifiedshadowapi.SQLUserResolver{DB: db},
		Nonces: unifiedshadowapi.RedisNonceStore{Client: rdb},
		Store:  unifiedsession.Store{DB: db},
	}
	healthHandler := nodeenrollment.HealthHandler{Nodes: nodeenrollment.SQLHealthNodeLookup{DB: db}, Store: nodeenrollment.RedisChallengeStore{Client: rdb}}
	router := statusapi.Router{Allowlist: store, ShadowHandler: shadowHandler, UnifiedShadowHandler: unifiedShadowHandler, NodeHealthHandler: healthHandler, Handlers: map[string]statusapi.OperationHandler{
		protocol.OperationUpClient:       operationHandler{connect: connect, kind: protocol.OperationUpClient},
		protocol.OperationUpClientRadius: operationHandler{connect: connect, kind: protocol.OperationUpClientRadius},
		protocol.OperationDownClient:     operationHandler{disconnect: disconnect, kind: protocol.OperationDownClient},
	}}

	srv := &http.Server{Addr: cfg.ListenAddr, Handler: router, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
	go func() {
		<-stop.Done()
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}()
	log.Printf("statusapi: listening")
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal("statusapi: HTTP server failed")
	}
	_ = db.Close()
	_ = rdb.Close()
}
