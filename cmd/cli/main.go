package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/fadecsolution/security-engine/internal/config"
	"github.com/fadecsolution/security-engine/internal/database"
)

func main() {
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	cfg := config.Load()

	switch os.Args[1] {
	case "health":
		checkHealth(cfg)

	case "indexes":
		createIndexes(cfg)

	case "version":
		fmt.Println("Security Engine CLI", cfg.AppVersion)

	default:
		printHelp()
	}
}

func printHelp() {
	fmt.Println(`
Security Engine CLI

Commands:
  health     Check MongoDB connection
  indexes    Create MongoDB indexes
  version    Print app version

Examples:
  go run ./cmd/cli health
  go run ./cmd/cli indexes
`)
}

func checkHealth(cfg config.Config) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.ConnectMongo(ctx, cfg)
	if err != nil {
		log.Fatal("mongo down: ", err)
	}

	defer func() {
		_ = db.Client.Disconnect(context.Background())
	}()

	fmt.Println("MongoDB connection: OK")
}

func createIndexes(cfg config.Config) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db, err := database.ConnectMongo(ctx, cfg)
	if err != nil {
		log.Fatal("mongo connection failed: ", err)
	}

	defer func() {
		_ = db.Client.Disconnect(context.Background())
	}()

	if err := database.EnsureMongoIndexes(ctx, db.Database); err != nil {
		log.Fatal("index creation failed: ", err)
	}

	fmt.Println("MongoDB indexes created")
}
