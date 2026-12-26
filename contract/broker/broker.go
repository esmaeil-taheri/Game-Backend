package broker

import "game-backend/entity"

type Publisher interface {
	Publish(event entity.Event, payload string)
}