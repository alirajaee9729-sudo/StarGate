// Command authapi is the rebuilt authentication service. It is intentionally
// configured only through an explicit environment and is not installed into
// the production systemd unit by this project stage.
package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	redis "github.com/go-redis/redis/v8"
	_ "github.com/go-sql-driver/mysql"
	"ovl-rebuilt-api/internal/allowlist"
	"ovl-rebuilt-api/internal/appconfig"
	"ovl-rebuilt-api/internal/auth"
)

func main() {
	cfg, err := appconfig.Load(os.Getenv)
	if err != nil {
		log.Fatal("authapi: invalid or missing runtime configuration")
	}
	if cfg.RedisAddr == "" {
		log.Fatal("authapi: Redis address is required")
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	allowed, err := allowlist.Start(ctx, cfg.AllowlistPath, time.Second)
	if err != nil {
		log.Fatal("authapi: allowlist could not be loaded")
	}
	if err := cfg.RequireMySQL(); err != nil {
		log.Fatal("authapi: MySQL policy DSN is required")
	}
	mysqlDB, err := sql.Open("mysql", cfg.MySQLDSN)
	if err != nil {
		log.Fatal("authapi: MySQL policy database unavailable")
	}
	defer mysqlDB.Close()
	mysqlDB.SetMaxOpenConns(10)
	mysqlDB.SetMaxIdleConns(5)
	mysqlDB.SetConnMaxLifetime(5 * time.Minute)
	pingCtx, pingCancel := context.WithTimeout(ctx, 5*time.Second)
	if err := mysqlDB.PingContext(pingCtx); err != nil {
		pingCancel()
		log.Fatal("authapi: MySQL policy database unavailable")
	}
	pingCancel()

	client := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr, Password: cfg.RedisPassword, DB: cfg.RedisDB})
	defer client.Close()
	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatal("authapi: Redis is unavailable")
	}

	handler := auth.HTTPHandler{Redis: auth.RedisClientAdapter{Client: client}, Policy: auth.MySQLPolicy{DB: mysqlDB}}
	mux := http.NewServeMux()
	authHandler := allowlistMiddleware{store: allowed, next: handler}
	mux.Handle("/ovs_auth_user_pass", authHandler)
	mux.Handle("/authapi", authHandler)
	server := &http.Server{Addr: cfg.ListenAddr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal("authapi: HTTP server stopped unexpectedly")
	}
}

type allowlistMiddleware struct {
	store *allowlist.Store
	next  http.Handler
}

func (m allowlistMiddleware) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || net.ParseIP(host) == nil || strings.TrimSpace(host) == "" || !m.store.Allowed(host) {
		log.Printf("authapi: denied request from remote=%q path=%q", r.RemoteAddr, r.URL.Path)
		http.Error(w, "Forbidden", http.StatusForbidden)
		return
	}
	m.next.ServeHTTP(w, r)
}
