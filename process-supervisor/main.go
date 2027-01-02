package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		for {
			<-ctx.Done()
			slog.Info("user killed the process")
			return
		}
	}()

	<-ctx.Done()

	slog.Info("PROCESS COMPLETED :: ")

}
