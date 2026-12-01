//go:build !change

package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"hse-go/2026-Exam-01-GopherArena/gopherarena/bots"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

type standing struct {
	Name   string `json:"name"`
	Played int    `json:"played"`
	Wins   int    `json:"wins"`
	Draws  int    `json:"draws"`
	Losses int    `json:"losses"`
	Points int    `json:"points"`
}

type matchSummary struct {
	ID        int         `json:"id"`
	Seed      int64       `json:"seed"`
	Names     [2]string   `json:"names"`
	Result    game.Result `json:"result"`
	Replay    string      `json:"replay"`
	BotHashes [2]string   `json:"bot_hashes,omitempty"`
}

type tournamentData struct {
	Version     string         `json:"version"`
	Mode        string         `json:"mode"`
	CompletedAt string         `json:"completed_at"`
	Standings   []standing     `json:"standings"`
	Matches     []matchSummary `json:"matches"`
}

type pairing struct {
	ID    int
	Seed  int64
	Names [2]string
}
type (
	matchPlayer         func(context.Context, pairing) (game.Replay, error)
	tournamentScheduler func(context.Context, int, func(context.Context, int) error) error
)

func playSequential(ctx context.Context, count int, play func(context.Context, int) error) error {
	for i := range count {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := play(ctx, i); err != nil {
			return err
		}
	}

	return ctx.Err()
}

func tournamentCommand(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("tournament", flag.ContinueOnError)
	namesFlag := fs.String(
		"bots",
		"baseline,random",
		"trusted built-in bots ("+strings.Join(bots.Names(), ", ")+")",
	)
	seeds := fs.Int("seeds", 8, "maps per pair, each played on both sides")

	out := fs.String("out", "arena-data", "result directory")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New("tournament accepts flags only")
	}

	names := strings.Split(*namesFlag, ",")
	for i := range names {
		names[i] = strings.TrimSpace(names[i])
		if _, err := bots.New(names[i]); err != nil {
			return err
		}
	}

	data, err := runTournament(
		ctx,
		names,
		*seeds,
		*out,
		"trusted-demo",
		playSequential,
		func(ctx context.Context, p pairing) (game.Replay, error) {
			l, err := bots.New(p.Names[0])
			if err != nil {
				return game.Replay{}, err
			}

			r, err := bots.New(p.Names[1])
			if err != nil {
				return game.Replay{}, err
			}

			return game.PlayMatch(ctx, p.Seed, [2]game.Bot{l, r})
		},
	)
	if err != nil {
		return err
	}

	for i, row := range data.Standings {
		fmt.Printf(
			"%d. %-16s %3d points  %d/%d/%d W/D/L\n",
			i+1,
			row.Name,
			row.Points,
			row.Wins,
			row.Draws,
			row.Losses,
		)
	}

	fmt.Printf(
		"%d matches, results: %s\n",
		len(data.Matches),
		filepath.Join(*out, "tournament.json"),
	)

	return nil
}

// This trusted scheduler is independent of the student's RunBatch.
func runTournament(
	ctx context.Context,
	names []string,
	seeds int,
	out, mode string,
	schedule tournamentScheduler,
	play matchPlayer,
) (tournamentData, error) {
	if len(names) < 2 || len(names) > 32 || seeds < 1 || seeds > 100 {
		return tournamentData{}, errors.New("require 2..32 bots and 1..100 seeds")
	}

	if len(names)*(len(names)-1)*seeds > 4096 {
		return tournamentData{}, errors.New("at most 4096 matches per tournament")
	}

	seen := make(map[string]bool)
	for _, name := range names {
		if name == "" || len(name) > 80 || seen[name] {
			return tournamentData{}, errors.New("unique bot names of 1..80 bytes required")
		}

		seen[name] = true
	}

	var nonce [8]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		return tournamentData{}, err
	}

	generation := hex.EncodeToString(nonce[:])

	var pairs []pairing

	for i := 0; i < len(names); i++ {
		for j := i + 1; j < len(names); j++ {
			for k := 0; k < seeds; k++ {
				for swap := 0; swap < 2; swap++ {
					ns := [2]string{names[i], names[j]}
					if swap == 1 {
						ns = [2]string{ns[1], ns[0]}
					}

					pairs = append(pairs, pairing{len(pairs), int64(1009 + k*7919), ns})
				}
			}
		}
	}

	matches := make([]matchSummary, len(pairs))
	err := schedule(ctx, len(pairs), func(ctx context.Context, i int) error {
		p := pairs[i]

		replay, err := play(ctx, p)
		if err != nil {
			return err
		}

		replay.Names = p.Names
		replay.Result.ID = p.ID
		name := fmt.Sprintf("match-%s-%06d.json", generation, p.ID)

		if err := saveJSON(filepath.Join(out, name), replay); err != nil {
			return err
		}

		matches[i] = matchSummary{p.ID, p.Seed, p.Names, replay.Result, name, replay.BotHashes}

		return nil
	})

	data := tournamentData{
		Version:     game.Version,
		Mode:        mode,
		CompletedAt: time.Now().UTC().Format(time.RFC3339),
	}

	committed := false
	defer func() {
		if !committed {
			for _, match := range data.Matches {
				_ = os.Remove(filepath.Join(out, match.Replay))
			}
		}
	}()

	for _, match := range matches {
		if match.Replay != "" {
			data.Matches = append(data.Matches, match)
		}
	}

	if err != nil {
		return data, err
	}

	rows := make(map[string]*standing)
	for _, n := range names {
		rows[n] = &standing{Name: n}
	}

	for _, m := range data.Matches {
		for player, n := range m.Names {
			r := rows[n]

			r.Played++
			if m.Result.Winner < 0 {
				r.Draws++
				r.Points++
			} else if m.Result.Winner == player {
				r.Wins++
				r.Points += 3
			} else {
				r.Losses++
			}
		}
	}

	for _, n := range names {
		data.Standings = append(data.Standings, *rows[n])
	}

	sort.Slice(data.Standings, func(i, j int) bool {
		a, b := data.Standings[i], data.Standings[j]
		if a.Points != b.Points {
			return a.Points > b.Points
		}

		if a.Wins != b.Wins {
			return a.Wins > b.Wins
		}

		return a.Name < b.Name
	})

	if err := ctx.Err(); err != nil {
		return data, err
	}

	if err := saveJSON(filepath.Join(out, "tournament.json"), data); err != nil {
		return data, err
	}

	committed = true

	return data, nil
}
