package main

import (
	"log/slog"
	"os"

	"github.com/DEV-BC/uptimeMonitor/internal/server"
)

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	s := server.New(addr)
	if err := s.Start(); err != nil {
		slog.Error("server stopped", "err", err)
		os.Exit(1)
	}
}
