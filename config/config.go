package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"

	"webhooker/internal/logger"

	"github.com/joho/godotenv"
)

var log = logger.LoggerWithPrefix("config")

type Config struct {
	Postgress PgConf
	Logger    Logger
}

type PgConf struct {
	User         string
	Password     string
	Host         string
	DbName       string
	MinIdle      int
	MaxConnCount int
	PrewarmConn  bool
}

type Logger struct {
	FileName string
}

func GetConfig() (*Config, error) {
	err := godotenv.Load()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			log.Info(".env file not found, using env variables")
		} else {
			return nil, fmt.Errorf("failed to load .env file: %w", err)
		}
	}

	user := os.Getenv("PG_USER")
	pass := os.Getenv("PG_PASS")
	host := os.Getenv("PG_HOST")
	dbName := os.Getenv("PG_DB_NAME")
	minIdle, _ := strconv.Atoi(os.Getenv("PG_MIN_IDLE"))
	maxConnCount, _ := strconv.Atoi(os.Getenv("PG_MAX_CONN_COUNT"))
	prewarmConn, _ := strconv.ParseBool(os.Getenv("PG_PREWARM_CONN"))

	if user == "" && pass == "" && host == "" && dbName == "" {
		return nil, fmt.Errorf("config fields is empty")
	}

	filename := os.Getenv("APP_LOG_FILE")

	return &Config{
		Postgress: PgConf{
			User:         user,
			Password:     pass,
			Host:         host,
			DbName:       dbName,
			MinIdle:      minIdle,
			MaxConnCount: maxConnCount,
			PrewarmConn:  prewarmConn,
		},
		Logger: Logger{
			FileName: filename,
		},
	}, nil
}
