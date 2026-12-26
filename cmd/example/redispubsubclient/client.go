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

	subscriber := redisAdapter.Client().Subscribe(context.Background(), string(topic))

	for {
		msg, err := subscriber.ReceiveMessage(context.Background())
		if err != nil {
			panic(err)
		}

		switch entity.Event(msg.Channel) {
		case topic:
			processUsersMatchedEvent(msg.Channel, msg.Payload)
		default:
			fmt.Println("invalid topic", msg.Channel)
		}
	}
}

func processUsersMatchedEvent(topic string, data string) {
	// payload, err := base64.StdEncoding.DecodeString(data)
	// if err != nil {
	// 	panic(err)
	// }

	// pbMu := matching.MatchedUsers{}
	// if err := proto.Unmarshal(payload, &pbMu); err != nil {
	// 	panic(err)
	// }

	// mu := entity.MatchedUsers{
	// 	Category: entity.Category(pbMu.Category),
	// 	UserIDs:  slice.MapFromUint64ToUint(pbMu.UserIds),
	// }

	mu := protobufencoder.DecodeMatchingUsersMatchedEvent(data)

	fmt.Println("Received message from " + topic + " topic.")
	fmt.Printf("matched users %+v\n", mu)
}
