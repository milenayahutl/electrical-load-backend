package handler

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

// Создание партии из 100 случайных приборов
func (h *Handler) CreateFeedCache(
	ctx context.Context,
	key string,
) error {

	ids, err := h.Repository.GetRandomElectricityConsumerIDs(100)
	if err != nil {
		return err
	}

	if len(ids) == 0 {
		return fmt.Errorf("опубликованные приборы не найдены")
	}

	values := make([]redis.Z, len(ids))

	for i, id := range ids {
		values[i] = redis.Z{
			Score:  float64(i + 1),
			Member: strconv.FormatUint(uint64(id), 10),
		}
	}

	_, err = h.Redis.TxPipelined(ctx, func(pipe redis.Pipeliner) error {
		pipe.Del(ctx, key)
		pipe.ZAdd(ctx, key, values...)
		pipe.Set(ctx, key+":position", 0, 24*time.Hour)
		pipe.Expire(ctx, key, 24*time.Hour)
		return nil
	})

	return err
}

// Получение очередного прибора
func (h *Handler) GetNextFeedID(
	ctx context.Context,
	key string,
) (int, error) {

	count, err := h.Redis.ZCard(ctx, key).Result()
	if err != nil {
		return 0, err
	}

	if count == 0 {
		if err := h.CreateFeedCache(ctx, key); err != nil {
			return 0, err
		}

		count, err = h.Redis.ZCard(ctx, key).Result()
		if err != nil {
			return 0, err
		}
	}

	position, err := h.Redis.Incr(ctx, key+":position").Result()
	if err != nil {
		return 0, err
	}

	if position > count {
		if err := h.CreateFeedCache(ctx, key); err != nil {
			return 0, err
		}

		position, err = h.Redis.Incr(ctx, key+":position").Result()
		if err != nil {
			return 0, err
		}
	}

	values, err := h.Redis.ZRange(
		ctx, key, position-1, position-1,
	).Result()

	if err != nil {
		return 0, err
	}

	if len(values) == 0 {
		return 0, fmt.Errorf("прибор не найден в ленте")
	}

	return strconv.Atoi(values[0])
}
