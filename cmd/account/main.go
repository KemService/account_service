// Command account chạy Account Service.
package main

import (
	"context"
	"flag"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/KemService/account_service/internal/app"
)

func main() {
	healthcheck := flag.Bool("healthcheck", false, "check the running service and exit")
	flag.Parse()
	if *healthcheck {
		os.Exit(check())
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Run(ctx); err != nil {
		slog.Error("service stopped", "error", err.Error())
		os.Exit(1)
	}
}

// check gọi /healthz trên cổng public; dùng cho healthcheck của Docker.
func check() int {
	addr := os.Getenv("PUBLIC_ADDR")
	if addr == "" {
		addr = ":8090"
	}
	_, port, err := net.SplitHostPort(addr)
	if err != nil {
		return 1
	}
	client := &http.Client{Timeout: 2 * time.Second}
	res, err := client.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		return 1
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return 1
	}
	return 0
}
