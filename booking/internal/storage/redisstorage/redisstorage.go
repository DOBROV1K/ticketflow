package redisstorage

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"github.com/DOBROV1K/ticketflow/booking/internal/models"
	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	client *redis.Client
	ttl    time.Duration
	limit  int
}

func NewRedisStorage(client *redis.Client, ttl time.Duration, limit int) *RedisStorage {
	return &RedisStorage{client: client, ttl: ttl, limit: limit}
}

func (s *RedisStorage) Close() error { return s.client.Close() }

func keys(order *models.OrderInfo) []string {
	prefix := fmt.Sprintf("booking:{%d}:", order.EventID)
	result := []string{fmt.Sprintf("%suser:%d", prefix, order.UserID)}

	for _, id := range order.SeatIDs {
		result = append(result, fmt.Sprintf("%sseat:%d", prefix, id))
	}

	return result
}

// Если другая бронь изменила один из ключей до EXEC, повторяем проверку.
func (s *RedisStorage) watch(ctx context.Context, watched []string, fn func(*redis.Tx) error) error {
	for i := 0; i < 8; i++ {
		err := s.client.Watch(ctx, fn, watched...)
		if err != redis.TxFailedErr {
			return err
		}
	}

	return fmt.Errorf("конфликт бронирования после %d попыток: %w", 8, redis.TxFailedErr)
}

func (s *RedisStorage) LockSeats(ctx context.Context, order *models.OrderInfo) error {
	if order.CheckSeats() != nil || s.ttl.Milliseconds() <= 0 || order.LockToken != "" {
		return models.ErrInvalidOrder
	}

	if len(order.SeatIDs) > s.limit {
		return models.ErrTicketLimit
	}

	watched := keys(order)
	userKey, seatKeys := watched[0], watched[1:]
	token := rand.Text()
	var expiresAt time.Time

	err := s.watch(ctx, watched, func(tx *redis.Tx) error {
		taken, err := tx.Exists(ctx, seatKeys...).Result()
		if err != nil {
			return err
		}

		if taken > 0 {
			return models.ErrSeatTaken
		}

		now, err := tx.Time(ctx).Result()
		if err != nil {
			return err
		}

		// Время истечения каждого места хранится в миллисекундах в его score.
		cutoff := fmt.Sprint(now.UnixMilli())
		active, err := tx.ZRangeByScoreWithScores(ctx, userKey, &redis.ZRangeBy{Min: "(" + cutoff, Max: "+inf"}).Result()
		if err != nil {
			return err
		}

		if len(active)+len(seatKeys) > s.limit {
			return models.ErrTicketLimit
		}

		expiresAt = now.Add(s.ttl).UTC().Truncate(time.Millisecond)

		// У старой брони может быть больший TTL, если настройки изменились.
		userExpiresAt := expiresAt
		if len(active) > 0 {
			last := time.UnixMilli(int64(active[len(active)-1].Score))
			if last.After(userExpiresAt) {
				userExpiresAt = last
			}
		}

		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			pipe.ZRemRangeByScore(ctx, userKey, "-inf", cutoff)

			for _, key := range seatKeys {
				pipe.Do(ctx, "SET", key, token, "PXAT", expiresAt.UnixMilli())
				pipe.ZAdd(ctx, userKey, redis.Z{Score: float64(expiresAt.UnixMilli()), Member: key})
			}

			pipe.PExpireAt(ctx, userKey, userExpiresAt)
			return nil
		})
		return err
	})
	if err != nil {
		return err
	}

	order.LockToken = token
	order.ExpiresAt = expiresAt

	return nil
}

// Старая бронь не должна снять блокировку нового покупателя.
func (s *RedisStorage) UnlockSeats(ctx context.Context, order *models.OrderInfo) error {
	if order.CheckSeats() != nil || order.LockToken == "" {
		return models.ErrInvalidOrder
	}

	watched := keys(order)
	userKey, seatKeys := watched[0], watched[1:]

	return s.watch(ctx, watched, func(tx *redis.Tx) error {
		tokens, err := tx.MGet(ctx, seatKeys...).Result()
		if err != nil {
			return err
		}

		_, err = tx.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
			for i, key := range seatKeys {
				if tokens[i] == order.LockToken {
					pipe.Del(ctx, key)
					pipe.ZRem(ctx, userKey, key)
				}
			}

			return nil
		})
		return err
	})
}
