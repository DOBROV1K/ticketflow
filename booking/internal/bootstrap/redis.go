package bootstrap

import (
	"context"
	"fmt"
	"net"
	"strconv"
	"time"

	"github.com/DOBROV1K/ticketflow/booking/config"
	"github.com/DOBROV1K/ticketflow/booking/internal/storage/redisstorage"
	"github.com/redis/go-redis/v9"
)

func InitRedis(cfg *config.Config) *redisstorage.RedisStorage {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client := redis.NewClient(&redis.Options{
		Addr:                  net.JoinHostPort(cfg.Redis.Host, strconv.Itoa(cfg.Redis.Port)),
		DB:                    cfg.Redis.DB,
		ContextTimeoutEnabled: true,
	})
	if err := client.Ping(ctx).Err(); err != nil {
		client.Close()
		panic(fmt.Errorf("подключение к Redis: %w", err))
	}

	settings := cfg.BookingServiceSettings
	return redisstorage.NewRedisStorage(client, settings.LockTTL, settings.MaxTicketsPerUserPerEvent)
}
