package main

import (
	"context"
	"log"

	"rag-blood/backend/internal/app"
	"rag-blood/backend/internal/config"
)

func main() {
	ctx := context.Background()
	module, err := app.New(ctx, config.Load())
	if err != nil {
		log.Fatal(err)
	}
	defer module.Close()

	module.StartBackgroundJobs(ctx)
	if err := module.Run(); err != nil {
		log.Fatal(err)
	}
}
