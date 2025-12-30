package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/mrxacker/rest-api/internal/app"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := app.RunApp(ctx); err != nil {
		panic(err)
	}
}
