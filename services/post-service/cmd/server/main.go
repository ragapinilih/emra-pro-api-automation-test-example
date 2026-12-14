// Command server runs post-service.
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

	"github.com/jackc/pgx/v5/pgxpool"

	"emra_pro/services/post-service/internal/httpapi"
	"emra_pro/services/post-service/internal/moderation"
	"emra_pro/services/post-service/internal/postgres"
	"emra_pro/services/post-service/internal/posts"
	"emra_pro/services/post-service/internal/users"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	pool, err := pgxpool.New(ctx, mustEnv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		return err
	}

	service := posts.NewService(
		postgres.NewStore(pool),
		users.NewClient(mustEnv("USER_SERVICE_URL")),
		moderation.NewClient(mustEnv("MODERATION_SERVICE_URL"), mustEnv("MODERATION_CALLBACK_URL")),
	)
	server := &http.Server{
		Addr:              ":8080",
		Handler:           httpapi.New(service, mustEnv("MODERATION_SECRET")),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdown)
	}()

	log.Printf("post-service listening on %s", server.Addr)
	if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func mustEnv(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatalf("%s is not set", name)
	}
	return value
}
