package main

import (
	"gameauth_v2/adapter/redis"
	"gameauth_v2/config"
	"gameauth_v2/delivery/grpcserver/presenceserver"
	"gameauth_v2/repository/redis/redispresence"
	"gameauth_v2/service/presenceservice"
)

func main() {
	cfg := config.Load("config.yml")

	redisAdapter := redis.New(cfg.Redis)

	presenceRepo := redispresence.New(redisAdapter)
	presenceSvc := presenceservice.New(cfg.PresenceService, presenceRepo)

	server := presenceserver.New(presenceSvc)
	server.Start()
}