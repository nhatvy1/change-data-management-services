package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"CDMS/internal/emulator"
)

func main() {
	port := getEnv("EMULATOR_PORT", "4100")
	seedCount, err := strconv.Atoi(getEnv("EMULATOR_SEED_COUNT", "12"))
	if err != nil || seedCount < 0 {
		log.Fatalf("invalid EMULATOR_SEED_COUNT: %q", getEnv("EMULATOR_SEED_COUNT", ""))
	}

	store := emulator.NewStore(seedCount)
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           emulator.NewServer(store).Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	log.Printf("inventory emulator listening on :%s (seed products: %d)", port, seedCount)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
