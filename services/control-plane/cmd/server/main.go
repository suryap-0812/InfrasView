package main

import (
	"bufio"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/infraview/cloud-platform/services/control-plane/internal/api"
	"github.com/infraview/cloud-platform/services/control-plane/internal/store"
	"github.com/infraview/cloud-platform/services/control-plane/internal/ws"
	"github.com/infraview/cloud-platform/services/discovery-engine/pkg/discovery"
	"github.com/infraview/cloud-platform/services/infrastructure-engine/pkg/infra"
	"github.com/jackc/pgx/v5/pgxpool"
)

func loadDotEnv(paths ...string) {
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			k, v, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			k = strings.TrimSpace(k)
			v = strings.Trim(strings.TrimSpace(v), `"'`)
			if k != "" && os.Getenv(k) == "" {
				_ = os.Setenv(k, v)
			}
		}
		_ = f.Close()
		log.Printf("loaded environment from %s", p)
		return
	}
}

func main() {
	loadDotEnv("deployments/local/.env", "../../deployments/local/.env", ".env")

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		if os.Getenv("AUTH_MODE") == "local" {
			dbURL = "postgres://infraview:infraview_dev@localhost:5433/infraview?sslmode=disable"
		} else {
			log.Fatal("DATABASE_URL must be set when AUTH_MODE is not local")
		}
	}

	port := os.Getenv("CONTROL_PLANE_PORT")
	if port == "" {
		port = "8080"
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("ping postgres: %v", err)
	}
	log.Println("connected to PostgreSQL")

	st := store.New(pool)
	disc := discovery.NewService()
	inf := infra.NewEngine()
	hub := ws.NewHub()

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      api.NewRouter(st, disc, inf, hub),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 120 * time.Second,
	}

	go func() {
		log.Printf("control-plane listening on :%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	log.Println("control-plane shut down cleanly")
}
