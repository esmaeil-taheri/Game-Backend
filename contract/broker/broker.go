package broker

import "gameauth_v2/entity"

type Publisher interface {
	Publish(event entity.Event, payload string)
}