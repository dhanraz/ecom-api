package main

import (
	"log"
	"os"

	"github.com/dhanraz/ecom-api/internal/env"
)

func main() {
	cfg := config{
		addr: ":8080",
		db: dbConfig{
			dsn: env.GetString("GOOSE_DBSTRING", "host=localhost user=postgres password=postgres dbname=ecomdb sslmode=disable"),
		},
	}

	api := application{
		config: cfg,
	}

	h := api.mount()
	if err := api.run(h); err != nil {
		log.Printf("server has failed to start, err: %s", err)
	}
	os.Exit(1)
}
