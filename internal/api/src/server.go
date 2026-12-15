package api

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/incodi404/hookr.git/internal/api/src/dependencies"
	"github.com/incodi404/hookr.git/internal/api/src/routes"
	"github.com/incodi404/hookr.git/pkg/db"
	ginlogger "github.com/incodi404/hookr.git/pkg/gin-logger"
	logruslogger "github.com/incodi404/hookr.git/pkg/logrus-logger"
	"github.com/incodi404/hookr.git/pkg/models"
	"github.com/incodi404/hookr.git/pkg/redis"
	"github.com/incodi404/hookr.git/pkg/utils"
)

func StartServer(config models.ServerConfig) (*gin.Engine, error) {

	// context
	ctx := context.Background()

	// gin logger
	ginlogger.ConfigGinLogger()
	logger := logruslogger.ConfigLogrus()

	// connect to db
	dbPool, sqlcQueries, err := db.ConnectPGPool(ctx, models.DBConfig{
		Host:     utils.GetEnv("POSTGRES_HOST", ""),
		Port:     utils.StrToInt(utils.GetEnv("POSTGRES_PORT", "")),
		DbName:   utils.GetEnv("POSTGRES_DB", ""),
		User:     utils.GetEnv("POSTGRES_USER", ""),
		Password: utils.GetEnv("POSTGRES_PASSWORD", ""),
	})
	if err != nil {
		logruslogger.Writer.Error("[DB] Error connecting with PG: " + err.Error())
		return nil, fmt.Errorf("[DB] Error connecting with PG: %w", err)
	}

	// connect to redis
	redisClient, err := redis.ConnectRedis(ctx, models.RdbConfig{
		Host:     utils.GetEnv("REDIS_HOST", ""),
		Port:     utils.GetEnv("REDIS_PORT", ""),
		Password: utils.GetEnv("REDIS_PASSWORD", ""),
		Db:       utils.StrToInt(utils.GetEnv("REDIS_DB", "")),
	}, logger)
	if err != nil {
		logruslogger.Writer.Error("[RDB] Error connecting with redis: " + err.Error())
		return nil, fmt.Errorf("[RDB] Error connecting with redis: %w", err)
	}

	// dependency
	deps := dependencies.Dependencies{
		RedisClient: redisClient,
		Db:          dbPool,
		Queries:     sqlcQueries,
	}

	// initialize repo, controllers, services and all
	conts := Init(deps)

	// http
	router := gin.Default()

	// include routes and initialize everything here
	routes.ConfigRoutes(router, conts)

	s := &http.Server{
		Addr:           config.Addr,
		Handler:        router,
		ReadTimeout:    time.Duration(config.ReadTimeout),
		WriteTimeout:   time.Duration(config.WriteTimeout),
		MaxHeaderBytes: config.MaxHeaderBytes,
	}

	fmt.Println("[API] Server is listening on: 7000")

	// start listening
	err = s.ListenAndServe()
	if err != nil {
		logruslogger.Writer.Error("[API] Error starting Gin server: " + err.Error())
		return nil, fmt.Errorf("[API] Error starting Gin server: %w", err)
	}

	return router, nil
}
