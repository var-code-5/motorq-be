package models

import (
	"context"

	log "github.com/sirupsen/logrus"

	"github.com/jackc/pgx/v5/pgxpool"
)

var pool *pgxpool.Pool
var ctx = context.Background()

func init() {
	// db_url := os.Getenv("POSTGRES_URL")
	// url, err := pgx.ParseConfig(db_url);
	// if err != nil{
	// 	log.Fatal("Invalid DB sting")
	// }

	var err error
    pool, err = pgxpool.New(ctx, "postgresql://admin:admin@localhost:5432/testdb");
    if err != nil {
        log.Fatal("Unable to connect to database:", err)
    }

    // Verify the connection
    if err := pool.Ping(ctx); err != nil {
        log.Fatal("Unable to ping database:", err)
    }

    log.Info("Connected to PostgreSQL database!")
}

func GetClient() *pgxpool.Pool{
	return pool;
}
