package dependencies

import (
	"github.com/incodi404/hookr.git/internal/api/src/controllers"
	"github.com/incodi404/hookr.git/pkg/db/sqlc"
	"github.com/incodi404/hookr.git/pkg/redis"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Dependencies struct {
	RedisClient *redis.RedisClient
	Db          *pgxpool.Pool
	Queries     *sqlc.Queries
}

type Controlles struct {
	AuthController *controllers.AuthController
}
