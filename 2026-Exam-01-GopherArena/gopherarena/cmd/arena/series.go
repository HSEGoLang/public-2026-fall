//go:build !change

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"

	arena "hse-go/2026-Exam-01-GopherArena/gopherarena"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/bots"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

func series(ctx context.Context, args []string) (err error) {
	fs := flag.NewFlagSet("series", flag.ContinueOnError)
	opponent := fs.String("opponent", "baseline", "built-in opponent")
	seed := fs.Int64("seed", 42, "first map seed")
	games := fs.Int("games", 20, "number of maps, each played on both sides")
	workers := fs.Int("workers", 4, "number of workers for RunBatch")
	training := fs.Bool("training", false, "play sequentially without RunBatch")

	if err = fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() != 0 || *games < 1 || *games > 1000 {
		return errors.New("series accepts flags only and requires 1..1000 maps")
	}

	if _, err = newBot("student", arena.NewBot); err != nil {
		return err
	}

	if _, err = bots.New(*opponent); err != nil {
		return err
	}

	factory := func() game.Bot {
		bot, _ := bots.New(*opponent)

		return bot
	}

	jobs := make([]game.Job, 0, *games*2)
	for i := range *games {
		mapSeed := *seed + int64(i)*97
		jobs = append(
			jobs,
			game.Job{ID: len(jobs), Seed: mapSeed, Bots: [2]game.Factory{arena.NewBot, factory}},
			game.Job{
				ID:   len(jobs) + 1,
				Seed: mapSeed,
				Bots: [2]game.Factory{factory, arena.NewBot},
			},
		)
	}

	sim := game.LocalSimulator{}

	var results []game.Result

	mode := "training"

	if *training {
		results = make([]game.Result, 0, len(jobs))

		for _, job := range jobs {
			result, playErr := sim.Play(ctx, job)
			if playErr != nil {
				return fmt.Errorf("match %d on seed %d: %w", job.ID, job.Seed, playErr)
			}

			results = append(results, result)
		}
	} else {
		defer func() {
			if recovered := recover(); recovered != nil {
				err = fmt.Errorf("RunBatch: %v (можно запустить series --training)", recovered)
			}
		}()

		mode = fmt.Sprintf("%d workers", *workers)

		results, err = arena.RunBatch(ctx, jobs, *workers, sim)
		if err != nil {
			return err
		}

		if len(results) != len(jobs) {
			return fmt.Errorf(
				"RunBatch returned %d results for %d matches",
				len(results),
				len(jobs),
			)
		}
	}

	points := 0.0

	for i, result := range results {
		if result.Winner < 0 {
			points += .5
		} else if result.Winner == i%2 {
			points++
		}
	}

	fmt.Printf("Your bot vs %s: %.1f / %d points (%.1f%%), %s\n", *opponent, points, len(results),
		100*points/float64(len(results)), mode)

	return nil
}
