//go:build !change

// Package bots contains the public baseline and deterministic random opponent.
package bots

import (
	"context"
	"fmt"
	"sort"

	"hse-go/2026-Exam-01-GopherArena/gopherarena/game"
)

var registry = map[string]func() game.Bot{
	"baseline": func() game.Bot { return baseline{} },
	"random":   func() game.Bot { return randomBot{} },
}

func Names() []string {
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}

	sort.Strings(names)

	return names
}

func New(name string) (game.Bot, error) {
	create, ok := registry[name]
	if !ok {
		return nil, fmt.Errorf("unknown bot %q", name)
	}

	return create(), nil
}

type baseline struct{}

func (baseline) Name() string { return "baseline" }
func (baseline) Decide(ctx context.Context, o game.Observation) (game.Action, error) {
	if err := ctx.Err(); err != nil {
		return game.Action{}, err
	}

	me := o.State.Fighters[o.Player]
	if me.Energy < 2 {
		return game.Action{Kind: "rest"}, nil
	}
	// The baseline greedily attacks the opponent's current position. It does
	// not predict movement, use guard, or anticipate the next beacon.
	if action, ok := attack(o); ok {
		return action, nil
	}

	goal := o.State.Beacons[o.State.ActiveBeacon]
	if manhattan(me.Position, goal) <= 1 {
		return game.Action{Kind: "rest"}, nil
	}

	return toward(o, goal, false), nil
}

type randomBot struct{}

func (randomBot) Name() string { return "random" }
func (randomBot) Decide(ctx context.Context, o game.Observation) (game.Action, error) {
	if err := ctx.Err(); err != nil {
		return game.Action{}, err
	}

	choices := candidates(o)
	// A pure state-derived seed gives reproducible replays and independent games;
	// there is no global RNG to race when BatchRunner runs several matches.
	x := uint64(
		o.State.Seed,
	) ^ uint64(
		o.State.Turn+1,
	)*0x9e3779b97f4a7c15 ^ uint64(
		o.Player+1,
	)*0xbf58476d1ce4e5b9
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31

	return choices[int(x%uint64(len(choices)))], nil
}

func dirs(player int) []string {
	if player == 1 {
		return []string{"left", "up", "down", "right"}
	}

	return []string{"right", "up", "down", "left"}
}

func vector(dir string) game.Point {
	switch dir {
	case "up":
		return game.Point{Y: -1}
	case "down":
		return game.Point{Y: 1}
	case "left":
		return game.Point{X: -1}
	default:
		return game.Point{X: 1}
	}
}
func plus(a, b game.Point) game.Point { return game.Point{X: a.X + b.X, Y: a.Y + b.Y} }
func abs(n int) int {
	if n < 0 {
		return -n
	}

	return n
}
func manhattan(a, b game.Point) int { return abs(a.X-b.X) + abs(a.Y-b.Y) }
func open(s game.State, p game.Point) bool {
	if p.X < 0 || p.Y < 0 || p.X >= s.Width || p.Y >= s.Height {
		return false
	}

	for _, wall := range s.Walls {
		if wall == p {
			return false
		}
	}

	return true
}

func line(s game.State, from, target game.Point) (string, bool) {
	for _, dir := range dirs(0) {
		p := from
		for n := 0; n < 4; n++ {
			p = plus(p, vector(dir))
			if !open(s, p) {
				break
			}

			if p == target {
				return dir, true
			}
		}
	}

	return "", false
}

func attack(o game.Observation) (game.Action, bool) {
	me, enemy := o.State.Fighters[o.Player], o.State.Fighters[1-o.Player]

	dir, seen := line(o.State, me.Position, enemy.Position)
	if !seen {
		return game.Action{}, false
	}

	if manhattan(me.Position, enemy.Position) == 1 && me.Energy >= 1 {
		return game.Action{Kind: "strike", Direction: dir}, true
	}

	if me.Energy >= 2 {
		return game.Action{Kind: "shoot", Direction: dir}, true
	}

	return game.Action{}, false
}

// toward uses a short BFS, not a hidden privileged engine operation. Opponent
// occupancy is excluded because the enemy may choose to stand still this turn.
func toward(o game.Observation, goal game.Point, dash bool) game.Action {
	s, me := o.State, o.State.Fighters[o.Player]
	opponent := s.Fighters[1-o.Player].Position

	type node struct {
		p     game.Point
		first string
	}

	seen := map[game.Point]bool{me.Position: true}

	queue := []node{{p: me.Position}}
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		if current.p == goal && current.first != "" {
			if dash && me.Energy >= 2 {
				middle := plus(me.Position, vector(current.first))

				end := plus(middle, vector(current.first))
				if open(s, end) && end != opponent &&
					manhattan(end, goal) < manhattan(middle, goal) {
					return game.Action{Kind: "dash", Direction: current.first}
				}
			}

			return game.Action{Kind: "move", Direction: current.first}
		}

		for _, dir := range dirs(o.Player) {
			p := plus(current.p, vector(dir))
			if !open(s, p) || seen[p] || p == opponent {
				continue
			}

			seen[p] = true

			first := current.first
			if first == "" {
				first = dir
			}

			queue = append(queue, node{p: p, first: first})
		}
	}

	return game.Action{Kind: "rest"}
}

func candidates(o game.Observation) []game.Action {
	me := o.State.Fighters[o.Player]

	result := []game.Action{{Kind: "rest"}, {Kind: "wait"}}
	if me.Energy >= 1 {
		result = append(result, game.Action{Kind: "guard"})
	}

	for _, dir := range dirs(o.Player) {
		p := plus(me.Position, vector(dir))
		if open(o.State, p) {
			result = append(result, game.Action{Kind: "move", Direction: dir})
			if me.Energy >= 2 && open(o.State, plus(p, vector(dir))) {
				result = append(result, game.Action{Kind: "dash", Direction: dir})
			}
		}

		if me.Energy >= 2 {
			result = append(result, game.Action{Kind: "shoot", Direction: dir})
		}

		if me.Energy >= 1 {
			result = append(result, game.Action{Kind: "strike", Direction: dir})
		}
	}

	return result
}
