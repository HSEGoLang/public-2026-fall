//go:build !change

package bots

import (
	"context"
	"testing"

	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

func TestPublicBotsFinishDeterministicMatch(t *testing.T) {
	for _, name := range []string{"baseline", "random"} {
		makePlayers := func() [2]game.Bot {
			one, err := New(name)
			if err != nil {
				t.Fatal(err)
			}

			two, err := New("baseline")
			if err != nil {
				t.Fatal(err)
			}

			return [2]game.Bot{one, two}
		}

		one, err := game.PlayMatch(context.Background(), 17, makePlayers())
		if err != nil {
			t.Fatal(err)
		}

		two, err := game.PlayMatch(context.Background(), 17, makePlayers())
		if err != nil {
			t.Fatal(err)
		}

		if one.Result != two.Result {
			t.Fatalf("%s is not deterministic", name)
		}

		if one.Result.Turns == 0 || one.Result.Turns > 120 {
			t.Fatalf("%s did not complete", name)
		}
	}

	if _, err := New("missing"); err == nil {
		t.Fatal("unknown bot must fail")
	}
}
