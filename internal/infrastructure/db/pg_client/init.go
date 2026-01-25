package pgclient

import (
	"context"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/raventowork0211/landmindAI/db/house_db"
	"github.com/raventowork0211/landmindAI/internal/infrastructure/config"
)

var (
	HousingStore *house_db.Queries
	once         = &sync.Once{}
)

func Get(cfg *config.Configuration) *house_db.Queries {
	var pool *pgxpool.Pool
	once.Do(func() {
		pool = Connect(cfg)
	},
	)

	HousingStore = house_db.New(pool)
	return HousingStore
}

func Connect(cfg *config.Configuration) *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), cfg.Server.DbURI)
	if err != nil {
	}
	return pool
}
