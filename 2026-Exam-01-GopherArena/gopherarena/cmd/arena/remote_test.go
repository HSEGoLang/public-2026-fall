//go:build !change

package main

import (
	"bytes"
	"strings"
	"testing"

	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

func TestRemoteRequiresURLAndToken(t *testing.T) {
	const gameURL = "http://127.0.0.1:8087/api/games/00000000-0000-4000-8000-000000000000"

	for _, tc := range []struct {
		name string
		args []string
	}{
		{"neither flag", nil},
		{"missing token", []string{"--url", gameURL}},
		{"missing URL", []string{"--token", "opaque-token"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run(t.Context(), append([]string{"remote"}, tc.args...), &stdout, &stderr)
			if code != 1 || !strings.Contains(stderr.String(), "--url and --token") {
				t.Fatalf("exit %d, stderr %q, want both required flags", code, stderr.String())
			}
		})
	}
}

func TestRemoteResultUsesPlayersPerspective(t *testing.T) {
	tests := []struct {
		name   string
		player int
		winner int
		reason string
		want   string
	}{
		{
			"left win",
			0,
			0,
			"ko",
			"Сторона 0 (слева), бот baseline — победа. Причина — нокаут. Раундов 7. Ваш счёт 5, соперника 2.\n",
		},
		{
			"right loss",
			1,
			0,
			"score",
			"Сторона 1 (справа), бот baseline — поражение. Причина — преимущество по очкам. Раундов 7. Ваш счёт 2, соперника 5.\n",
		},
		{
			"right win",
			1,
			1,
			"hp",
			"Сторона 1 (справа), бот baseline — победа. Причина — преимущество по здоровью. Раундов 7. Ваш счёт 2, соперника 5.\n",
		},
		{
			"double knockout",
			0,
			-1,
			"double_ko",
			"Сторона 0 (слева), бот baseline — ничья. Причина — двойной нокаут. Раундов 7. Ваш счёт 5, соперника 2.\n",
		},
		{
			"draw",
			1,
			-1,
			"draw",
			"Сторона 1 (справа), бот baseline — ничья. Причина — равный результат. Раундов 7. Ваш счёт 2, соперника 5.\n",
		},
		{
			"stopped",
			1,
			-1,
			"stopped",
			"Сторона 1 (справа), бот baseline — партия остановлена. Причина — остановка дуэли. Раундов 7. Ваш счёт 2, соперника 5.\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer

			printRemoteResult(&out, tt.player, "baseline", game.Result{
				Winner: tt.winner, Reason: tt.reason, Turns: 7, Scores: [2]int{5, 2},
			})

			if got := out.String(); got != tt.want {
				t.Fatalf("report = %q, want %q", got, tt.want)
			}
		})
	}
}
