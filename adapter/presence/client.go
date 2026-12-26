package presence

import (
	"context"
	"game-backend/contract/goproto/presence"
	"game-backend/param"
	"game-backend/pkg/protobufmapper"
	"game-backend/pkg/slice"

	"google.golang.org/grpc"
)

type Client struct {
	address string
}

func New(address string) Client {
	return Client{
		address: address,
	}
}

func (c Client) GetPresence(ctx context.Context, request param.GetPresenceRequest) (param.GetPresenceResponse, error) {
	// TODO - use richerror on all adapter methods

	// TODO - what's the best practice for reliable communication
	// retry for connection time out?!
	// TODO -  is it okay to create new connection for every method call?
	conn, err := grpc.Dial(c.address, grpc.WithInsecure())
	if err != nil {
		return param.GetPresenceResponse{}, err
	}
	defer conn.Close()

	client := presence.NewPresenceServiceClient(conn)

	res, err := client.GetPresence(ctx,
		&presence.GetPresenceRequest{
			UserIds: slice.MapFromUintToUint64(request.UserIDs),
		})
	if err != nil {
		return param.GetPresenceResponse{}, err
	}

	return protobufmapper.MapGetPresenceResponseFromProtobuf(res), nil
}
