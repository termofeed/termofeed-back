package room

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/termofeed/termofeed-back/internal/api/gen"
	"github.com/termofeed/termofeed-back/internal/clock"
	"github.com/termofeed/termofeed-back/internal/store"
	"github.com/termofeed/termofeed-back/internal/ws"
)

// Reações que saem da janela geram um novo resumo, sem depender de outra reação (RF-020).
func TestService_Tick_RefreshesSummaryWhenReactionsExpire(t *testing.T) {
	ctx := context.Background()
	fake := clock.NewFakeClock(time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC))
	svc := NewService(store.NewMemoryStore(), fake, ws.NewHub(), "http://localhost:5173", 24)

	created, err := svc.CreateRoom(ctx, gen.CreateRoomRequest{DurationMinutes: 60})
	if err != nil {
		t.Fatal(err)
	}
	code := created.Room.Code
	joined, err := svc.JoinRoom(ctx, code, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SendReaction(ctx, code, joined.ParticipantToken, gen.ReactionRequest{Emoji: "😂"}); err != nil {
		t.Fatal(err)
	}

	state := func() string {
		svc.mu.Lock()
		defer svc.mu.Unlock()
		return svc.lastSummaryState[code]
	}
	check := func(want string) {
		t.Helper()
		svc.Tick(ctx)
		if got := state(); got != want {
			t.Fatalf("resumo enviado = %q, esperado %q", got, want)
		}
	}

	all := "30s|😂=1;1m|😂=1;5m|😂=1;"
	check(all)
	fake.Advance(31 * time.Second)
	check(strings.Replace(all, "30s|😂=1;", "30s;", 1))
	fake.Advance(30 * time.Second)
	check("30s;1m;5m|😂=1;")
	fake.Advance(5 * time.Minute)
	check("30s;1m;5m;")
}
