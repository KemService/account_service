// Package app ghép các module, gắn route và chạy ba HTTP server.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/KemService/account_service/internal/admin"
	"github.com/KemService/account_service/internal/audit"
	"github.com/KemService/account_service/internal/auth"
	"github.com/KemService/account_service/internal/ban"
	"github.com/KemService/account_service/internal/game"
	"github.com/KemService/account_service/internal/mailer"
	"github.com/KemService/account_service/internal/platform/config"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
	"github.com/KemService/account_service/internal/platform/ratelimit"
	"github.com/KemService/account_service/internal/player"
	"github.com/KemService/account_service/internal/servicekey"
	"github.com/KemService/account_service/internal/settings"
	"github.com/KemService/account_service/internal/social"
	"github.com/KemService/account_service/internal/verify"
	"github.com/KemService/account_service/migrations"
)

// Handlers là ba HTTP handler, mỗi đối tượng một cổng.
type Handlers struct {
	Public   http.Handler
	Admin    http.Handler
	Internal http.Handler
	// Cleanup xóa dữ liệu đã hết hạn; Run gọi định kỳ.
	Cleanup func(context.Context) error
}

// Build ghép module trên một DB đã migrate. Đây là nơi duy nhất nối các module.
func Build(ctx context.Context, cfg *config.Config, db *postgres.DB) (Handlers, error) {
	limiter := ratelimit.New()
	auditLog := audit.NewService(db)
	appSettings := settings.NewService(db)
	players := player.NewService(db, appSettings)
	games := game.NewService(db)
	bans := ban.NewService(db)
	keys := servicekey.NewService(db)
	identities := social.NewService(db, cfg.SecretsKey, cfg.OutboundHTTP)
	mail := mailer.NewService(db, cfg.SecretsKey)
	sessions, err := auth.NewService(db, players, bans, identities, mail, appSettings, limiter, auth.Options{
		AccessTTL: cfg.AccessTTL, RefreshTTL: cfg.RefreshTTL,
		MaxFailures: cfg.LoginMaxFailures, Window: cfg.LoginWindow, IPPerMinute: cfg.IPPerMinute,
		PublicURL: cfg.PublicAPIURL,
	})
	if err != nil {
		return Handlers{}, err
	}
	admins, err := admin.NewService(db, limiter, auditLog, admin.Options{
		SessionTTL: cfg.AdminSessionTTL, CookieSecure: cfg.AdminCookieSecure,
		MaxFailures: cfg.LoginMaxFailures, Window: cfg.LoginWindow, IPPerMinute: cfg.IPPerMinute,
	})
	if err != nil {
		return Handlers{}, err
	}
	if err := admins.SeedRoot(ctx, cfg.AdminInitUser, cfg.AdminInitPassword); err != nil {
		return Handlers{}, err
	}

	public := http.NewServeMux()
	sessions.RegisterPublic(public)
	players.RegisterPublic(public, sessions.Guard, games, bans, sessions.ConfirmPassword)

	api := http.NewServeMux()
	admins.Register(api)
	players.RegisterAdmin(api, admins, auditLog, bans)
	sessions.RegisterAdmin(api, admins, auditLog)
	games.RegisterAdmin(api, admins, auditLog)
	bans.RegisterAdmin(api, admins, auditLog, players)
	auditLog.RegisterAdmin(api, admins)
	keys.RegisterAdmin(api, admins, auditLog)
	identities.RegisterAdmin(api, admins, auditLog)
	appSettings.RegisterAdmin(api, admins, auditLog)
	mail.RegisterAdmin(api, admins, auditLog)
	api.HandleFunc("GET /api/admin/api-urls", admins.Read(func(w http.ResponseWriter, r *http.Request) {
		httpx.OK(w, map[string]string{"public_url": cfg.PublicAPIURL, "internal_url": cfg.InternalAPIURL})
	}))
	api.HandleFunc("/", httpx.NotFound)

	adminMux := http.NewServeMux()
	adminMux.Handle("/api/", admin.CSRF(api))
	adminMux.Handle("/", webUI(cfg.AdminWebDir))

	internal := http.NewServeMux()
	(&verify.Service{Sessions: sessions, Games: games, Bans: bans, Data: players, Tokens: players}).Register(internal, keys.Guard)
	players.RegisterInternal(internal, keys.Guard, games, bans)

	for _, mux := range []*http.ServeMux{public, adminMux, internal} {
		httpx.Health(mux, db.Ping)
	}
	public.HandleFunc("/", httpx.NotFound)
	internal.HandleFunc("/", httpx.NotFound)

	return Handlers{
		Public:   httpx.Base(httpx.CORS(public, cfg.CORSOrigins), cfg.TrustProxy),
		Admin:    httpx.Base(adminMux, cfg.TrustProxy),
		Internal: httpx.Base(internal, false),
		Cleanup:  players.DeleteExpiredDataTokens,
	}, nil
}

// webUI phục vụ trang Admin đã build; đường dẫn không phải file trả index.html.
func webUI(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		name := filepath.Join(dir, filepath.FromSlash(path.Clean("/"+r.URL.Path)))
		if info, err := os.Stat(name); err == nil && !info.IsDir() {
			files.ServeHTTP(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/assets/") {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, filepath.Join(dir, "index.html"))
	})
}

// every chạy task theo chu kỳ đến khi ctx bị hủy; lỗi chỉ ghi log để lần sau chạy lại.
func every(ctx context.Context, interval time.Duration, task func(context.Context) error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := task(ctx); err != nil && ctx.Err() == nil {
				slog.Error("cleanup failed", "error", err.Error())
			}
		}
	}
}

// Run khởi động dịch vụ và chạy đến khi ctx bị hủy.
func Run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		return errors.New("LOG_LEVEL must be debug, info, warn or error")
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})))

	db, err := postgres.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer db.Close()
	if cfg.MigrateOnStart {
		if err := db.Migrate(ctx, migrations.Files); err != nil {
			return err
		}
	}
	h, err := Build(ctx, cfg, db)
	if err != nil {
		return err
	}

	servers := []*http.Server{
		{Addr: cfg.PublicAddr, Handler: h.Public},
		{Addr: cfg.AdminAddr, Handler: h.Admin},
		{Addr: cfg.InternalAddr, Handler: h.Internal},
	}
	failed := make(chan error, len(servers))
	for _, srv := range servers {
		srv.ReadHeaderTimeout = 5 * time.Second
		srv.ReadTimeout = 15 * time.Second
		srv.WriteTimeout = 30 * time.Second
		srv.IdleTimeout = 60 * time.Second
		// Mở cổng trước để lỗi trùng cổng báo ngay.
		listener, err := net.Listen("tcp", srv.Addr)
		if err != nil {
			return fmt.Errorf("listen on %s: %w", srv.Addr, err)
		}
		slog.Info("listening", "addr", srv.Addr)
		go func() {
			if err := srv.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
				failed <- err
			}
		}()
	}

	go every(ctx, time.Minute, h.Cleanup)

	select {
	case <-ctx.Done():
	case err = <-failed:
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	for _, srv := range servers {
		err = errors.Join(err, srv.Shutdown(shutdown))
	}
	return err
}
