package main

import (
	"game-backend/adapter/redis"
	"game-backend/config"
	"game-backend/delivery/grpcserver/presenceserver"
	"game-backend/repository/redis/redispresence"
	"game-backend/service/presenceservice"
)

func main() {
	cfg := config.Load("config.yml")

	redisAdapter := redis.New(cfg.Redis)

	presenceRepo := redispresence.New(redisAdapter)
	presenceSvc := presenceservice.New(cfg.PresenceService, presenceRepo)

	server := presenceserver.New(presenceSvc)
	server.Start()
}