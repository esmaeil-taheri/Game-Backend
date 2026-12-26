package main

import (
	"context"
	"fmt"
	"game-backend/adapter/redis"
	"game-backend/config"
	"game-backend/entity"
	"game-backend/pkg/protobufencoder"
)

func main() {
	cfg := config.Load("config.yml")

	redisAdapter := redis.New(cfg.Redis)

	topic := entity.MatchingUsersMatchedEvent

	mu := entity.MatchedUsers{
		Category: entity.FootballCategory,
		UserIDs:  []uint{1, 4},
	}

	payload := protobufencoder.EncodeMatchingUsersMatchedEvent(mu)

	if err := redisAdapter.Client().Publish(context.Background(), string(topic), payload).Err(); err != nil {
		panic(fmt.Sprintf("publish err: %v", err))
	}
}