package posgres

import (
	"context"
	"database/sql"
	"fmt"
	"runtime"
	"webhooker/config"
	logUtil "webhooker/internal/logger"

	_ "github.com/lib/pq"
)

const (
	driverName = "postgres"
	gpxName    = "pgx"
	sslMode    = "disable"
)

var logger = logUtil.LoggerWithPrefix("postgres")

type PgClient struct {
	Client *sql.DB
}

func NewPgClient(cfg *config.PgConf) (*PgClient, error) {
	// pool settings
	// inspired by https://medium.com/@neelkanthsingh.jr/understanding-database-connection-pools-and-the-pgx-library-in-go-3087f3c5a0c

	connectionStr := fmt.Sprintf("postgres://%s:%s@%s/%s?sslmode=%s", cfg.User, cfg.Password, cfg.Host, cfg.DbName, sslMode)

	db, err := sql.Open(driverName, connectionStr)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to db: %w", err)
	}
	db.SetMaxOpenConns(cfg.MaxConnCount)
	db.SetMaxIdleConns(cfg.MinIdle)

	if cfg.PrewarmConn {
		cores := runtime.NumCPU()
		logger.Info("prewarming connections for cores", "number:", cores)
		for i := 0; i < cores; i++ {
			go func() {
				c, err := db.Conn(context.Background())
				if err != nil {
					logger.Info("failed to get connection from pool", "err:", err)
					return
				}
				c.Close()
			}()
		}
	}

	return &PgClient{
		Client: db,
	}, nil
}

func (c *PgClient) Close() error {
	return c.Client.Close()
}
