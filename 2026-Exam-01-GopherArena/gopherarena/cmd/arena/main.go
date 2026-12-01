//go:build !change

// Command arena runs the local arena with the solution linked into this build.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	arena "hse-go/2026-Exam-01-GopherArena/gopherarena"
	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

type arenaCommand struct {
	name        string
	description string
	run         func(context.Context, []string, io.Writer) error
}

var commands = []arenaCommand{
	simpleCommand("serve", "Run the local arena and replay viewer", serveCommand),
	simpleCommand("demo", "Play a match and save its replay", demo),
	simpleCommand("series", "Play a mirrored series against a built-in bot", series),
	{"remote", "Play a duel over the HTTP API", remoteCommand},
	simpleCommand("tournament", "Run a tournament between built-in bots", tournamentCommand),
}

func simpleCommand(
	name, description string, run func(context.Context, []string) error,
) arenaCommand {
	return arenaCommand{
		name:        name,
		description: description,
		run: func(ctx context.Context, args []string, _ io.Writer) error {
			return run(ctx, args)
		},
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, "Usage: arena <command> [options]\n\nCommands:\n")

	for _, command := range commands {
		fmt.Fprintf(w, "  %-15s%s\n", command.name, command.description)
	}

	fmt.Fprint(w, `  help           Show this help

Run arena <command> --help for command options.
`)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if code := run(ctx, os.Args[1:], os.Stdout, os.Stderr); code != 0 {
		os.Exit(code)
	}
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	name := "help"
	if len(args) > 0 {
		name, args = args[0], args[1:]
	}

	switch name {
	case "--help", "-h", "help":
		printUsage(stdout)
		return 0
	}

	for _, command := range commands {
		if command.name != name {
			continue
		}

		err := command.run(ctx, args, stdout)
		if errors.Is(err, errRemoteAlreadyFinished) {
			return 1
		}

		if err != nil && !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(stderr, "arena:", err)
			return 1
		}

		return 0
	}

	fmt.Fprintf(stderr, "arena: unknown command %q\n", name)
	printUsage(stderr)

	return 1
}

func serveCommand(ctx context.Context, args []string) error {
	return serveUI(ctx, args, arenaUIOptions())
}

func arenaUIOptions() uiOptions {
	options := uiOptions{
		StudentBot: arena.NewBot,
		NewServer:  arena.NewServer,
	}
	if probeRemote() {
		options.RemotePlay = runRemote
	}

	return options
}

func demo(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("demo", flag.ContinueOnError)
	left := fs.String("left", "baseline", "left bot (student, baseline, random)")
	right := fs.String("right", "random", "right bot (student, baseline, random)")
	seed := fs.Int64("seed", 42, "map seed")

	out := fs.String("out", "arena-data/demo.json", "replay file")
	if err := fs.Parse(args); err != nil {
		return err
	}

	if fs.NArg() != 0 {
		return errors.New("demo accepts flags only")
	}

	l, err := newBot(*left, arena.NewBot)
	if err != nil {
		return err
	}

	r, err := newBot(*right, arena.NewBot)
	if err != nil {
		return err
	}

	replay, err := game.PlayMatch(ctx, *seed, [2]game.Bot{l, r})
	if err != nil {
		return err
	}

	replay.Names = [2]string{*left, *right}
	if err := saveJSON(*out, replay); err != nil {
		return err
	}

	fmt.Printf(
		"%s vs %s: winner=%d, turns=%d, score=%v, reason=%s\nReplay: %s\n",
		*left,
		*right,
		replay.Result.Winner,
		replay.Result.Turns,
		replay.Result.Scores,
		replay.Result.Reason,
		*out,
	)

	return nil
}

func saveJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	f, err := os.CreateTemp(filepath.Dir(path), ".arena-*.tmp")
	if err != nil {
		return err
	}

	tmp := f.Name()
	defer os.Remove(tmp)

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")

	if err := enc.Encode(value); err != nil {
		f.Close()
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	return os.Rename(tmp, path)
}
