package livekit

import (
	"time"

	"github.com/livekit/protocol/auth"
	lksdk "github.com/livekit/server-sdk-go/v2"
)

// Service holds the LiveKit API key pair and the admin client.
// It is the only place that knows the LiveKit API secret.
type Service struct {
	url       string
	apiKey    string
	apiSecret string
	rooms     *lksdk.RoomServiceClient
}

func NewService(url, apiKey, apiSecret string) *Service {
	// server-sdk-go accepts ws:// and converts it to http:// internally
	return &Service{
		url:       url,
		apiKey:    apiKey,
		apiSecret: apiSecret,
		rooms:     lksdk.NewRoomServiceClient(url, apiKey, apiSecret),
	}
}

// URL is the address the client uses to connect to LiveKit.
func (s *Service) URL() string {
	return s.url
}

// Token signs a LiveKit join token for one participant in one room.
// room is the business room code and identity must be unique within that room.
func (s *Service) Token(room, identity, name string, ttl time.Duration) (string, error) {
	grant := &auth.VideoGrant{
		RoomJoin: true,
		Room:     room,
	}
	// Every participant can publish mic/screen tracks and subscribe to others.
	// The "only one screen share" rule is enforced by our business layer, not by grants.
	grant.SetCanPublish(true)
	grant.SetCanSubscribe(true)
	// Text chat goes through our own WebSocket, so LiveKit data packets are not needed.
	grant.SetCanPublishData(false)

	token := auth.NewAccessToken(s.apiKey, s.apiSecret).
		SetIdentity(identity).
		SetName(name).
		SetValidFor(ttl).
		SetVideoGrant(grant)

	return token.ToJWT()
}
