package models

import (
	"context"
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var pool *pgxpool.Pool
var ctx = context.Background()

func init() {
	db_url := os.Getenv("POSTGRES_URL")
	url, err := pgx.ParseConfig(db_url);
	if err != nil{
		log.Fatal("Invalid DB sting")
	}

    pool, err := pgxpool.New(ctx, url.ConnString());
    if err != nil {
        log.Fatal("Unable to connect to database:", err)
    }

    // Verify the connection
    if err := pool.Ping(ctx); err != nil {
        log.Fatal("Unable to ping database:", err)
    }

    fmt.Println("Connected to PostgreSQL database!")
}

func GetClient() *pgxpool.Pool{
	return pool;
}
