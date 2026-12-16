package livekit

import (
	"context"
	"testing"
	"time"

	lkproto "github.com/livekit/protocol/livekit"
)

func TestToken(t *testing.T) {
	s := NewService("ws://127.0.0.1:7880", "devkey", "secret")

	token, err := s.Token("123456", "1", "alice", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(token)

	// also test the admin client can reach LiveKit
	resp, err := s.rooms.ListRooms(context.Background(), &lkproto.ListRoomsRequest{})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("rooms: %d", len(resp.Rooms))
}
