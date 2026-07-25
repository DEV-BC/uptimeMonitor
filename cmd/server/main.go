package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DEV-BC/uptimeMonitor/internal/checker"
	"github.com/DEV-BC/uptimeMonitor/internal/server"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	chkr := checker.New(5, 10*time.Second)
	jobs := make(chan checker.Job, 100)
	results := make(chan checker.Result, 100)

	resultsDone := make(chan struct{})

	go func() {
		defer close(resultsDone)
		for result := range results {
			if result.Err != nil {
				slog.Error("check failed", "url", result.URL, "err", result.Err)
				continue
			}

			slog.Info("check complete", "url", result.URL, "status", result.Status, "latency", result.Latency)
		}
	}()

	checkerDone := make(chan struct{})
	go func() {
		chkr.Run(ctx, jobs, results)
		close(checkerDone)
	}()

	testURLs := []string{
		"https://google.com",
		"https://github.com",
		"https://cloudflare.com",
	}

	for _, url := range testURLs {
		jobs <- checker.Job{URL: url}
	}

	s := server.New(addr)
	go func() {
		if err := s.Start(); err != nil {
			slog.Error("server stopped", "err", err)
		}
	}()

	<-quit
	slog.Info("shutdown signal received")

	cancel()
	close(jobs)
	<-checkerDone
	close(results)
	<-resultsDone

	slog.Info("shutdown complete")
}
