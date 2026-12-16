package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/opendatahub/tenancy-api/internal/api"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := api.NewServer().Start(ctx); err != nil {
		log.Fatal(err)
	}
}
