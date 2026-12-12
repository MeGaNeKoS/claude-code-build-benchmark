package main

import (
	"log/slog"
	"os"
	"room-booking/app"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stderr, nil)))
	if err := app.Run(os.Args[1:]); err != nil {
		slog.Error("service stopped", "error", err)
		os.Exit(1)
	}
}
