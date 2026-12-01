//go:build !change

package game

import (
	"fmt"
	"math/rand"
	"sort"
)

const (
	BoardSize = 11
	MaxHP     = 12
	MaxEnergy = 6
	TurnLimit = 120
)

var directions = map[string]Point{
	"up": {X: 0, Y: -1}, "down": {X: 0, Y: 1},
	"left": {X: -1, Y: 0}, "right": {X: 1, Y: 0},
}

// New returns a reproducible arena. Walls are mirrored across the vertical
// centre line and all open cells remain connected. Spawn and beacon zones are
// kept clear, so every generated arena has a reachable objective.
func New(seed int64) State {
	s := State{
		Version: Version, Seed: seed, MaxTurns: TurnLimit,
		Width: BoardSize, Height: BoardSize, StormInset: -1, Winner: -1,
		Beacons: []Point{{X: 5, Y: 3}, {X: 5, Y: 5}, {X: 5, Y: 7}},
		Fighters: [2]Fighter{
			{Position: Point{X: 1, Y: 5}, HP: MaxHP, Energy: 4},
			{Position: Point{X: 9, Y: 5}, HP: MaxHP, Energy: 4},
		},
	}
	s.ActiveBeacon = beaconFor(seed, 0, len(s.Beacons))

	var candidates []Point

	for y := 1; y < BoardSize-1; y++ {
		for x := 1; x < BoardSize/2; x++ {
			p := Point{X: x, Y: y}

			protected := distance(p, s.Fighters[0].Position) <= 1
			for _, b := range s.Beacons {
				protected = protected || distance(p, b) <= 1
			}

			if !protected {
				candidates = append(candidates, p)
			}
		}
	}

	rng := rand.New(rand.NewSource(seed))
	rng.Shuffle(
		len(candidates),
		func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] },
	)

	for _, p := range candidates {
		if len(s.Walls) >= 12 {
			break
		}

		oldLen := len(s.Walls)

		s.Walls = append(s.Walls, p, Point{X: BoardSize - 1 - p.X, Y: p.Y})
		if !connected(s) {
			s.Walls = s.Walls[:oldLen]
		}
	}

	sort.Slice(s.Walls, func(i, j int) bool {
		if s.Walls[i].Y == s.Walls[j].Y {
			return s.Walls[i].X < s.Walls[j].X
		}

		return s.Walls[i].Y < s.Walls[j].Y
	})

	return s
}

// Observe transfers ownership of the snapshot to a bot. Mutating the returned
// slices cannot affect the engine, another bot, or an earlier replay frame.
func Observe(
	s State,
	player int,
) Observation {
	return Observation{Player: player, State: clone(s)}
}

// Valid checks only action structure. Lack of energy and blocked paths are
// resolved as wait by Step, without making a malformed protocol message valid.
func Valid(a Action) bool {
	switch a.Kind {
	case "move", "dash", "shoot", "strike":
		_, ok := directions[a.Direction]
		return ok
	case "guard", "rest", "wait":
		return a.Direction == ""
	default:
		return false
	}
}

// Step resolves both intentions from one snapshot. Damage is accumulated before
// application, so an attack by a fighter killed in this round still lands.
func Step(s State, actions [2]Action) (State, []Event, error) {
	if s.Finished {
		return clone(s), nil, fmt.Errorf("game already finished")
	}

	for i, a := range actions {
		if !Valid(a) {
			return clone(
					s,
				), nil, fmt.Errorf(
					"player %d: invalid action %q/%q",
					i,
					a.Kind,
					a.Direction,
				)
		}
	}

	next := clone(s)

	var events []Event

	effective := actions
	dest := [2]Point{s.Fighters[0].Position, s.Fighters[1].Position}
	guarded := [2]bool{}

	for i, a := range actions {
		cost := actionCost(a.Kind)
		if s.Fighters[i].Energy < cost {
			effective[i] = Action{Kind: "wait"}
			events = append(
				events,
				Event{Kind: "wait", Player: i, Position: dest[i], Text: "not enough energy"},
			)

			continue
		}

		if a.Kind == "move" || a.Kind == "dash" {
			steps := 1
			if a.Kind == "dash" {
				steps = 2
			}

			p, d := dest[i], directions[a.Direction]
			legal := true

			for n := 0; n < steps; n++ {
				p = add(p, d)
				if !walkable(s, p) {
					legal = false
					break
				}
			}

			if !legal {
				effective[i] = Action{Kind: "wait"}
				events = append(
					events,
					Event{Kind: "wait", Player: i, Position: dest[i], Text: "blocked path"},
				)

				continue
			}

			dest[i] = p
		}

		next.Fighters[i].Energy -= cost
		if a.Kind == "guard" {
			guarded[i] = true
		}

		if a.Kind == "rest" {
			next.Fighters[i].Energy = min(MaxEnergy, next.Fighters[i].Energy+3)
		}
	}

	if dest[0] == dest[1] ||
		(dest[0] == s.Fighters[1].Position && dest[1] == s.Fighters[0].Position) {
		for i := range dest {
			if dest[i] != s.Fighters[i].Position {
				events = append(
					events,
					Event{
						Kind:     "collision",
						Player:   i,
						Position: dest[i],
						Text:     "movement cancelled",
					},
				)
			}

			dest[i] = s.Fighters[i].Position
		}
	}

	for i := range dest {
		next.Fighters[i].Position = dest[i]
		if dest[i] != s.Fighters[i].Position {
			events = append(
				events,
				Event{
					Kind:     effective[i].Kind,
					Player:   i,
					Position: dest[i],
					Text:     effective[i].Direction,
				},
			)
		}
	}

	damage := [2]int{}

	for i, a := range effective {
		target := 1 - i

		switch a.Kind {
		case "shoot":
			p, d := dest[i], directions[a.Direction]
			for n := 0; n < 4; n++ {
				p = add(p, d)
				if !walkable(next, p) {
					break
				}

				if p == dest[target] {
					hit := 3
					if guarded[target] {
						hit = 1
					}

					damage[target] += hit

					break
				}
			}

			events = append(events, Event{Kind: "shoot", Player: i, Position: p, Text: a.Direction})
		case "strike":
			p := add(dest[i], directions[a.Direction])
			if p == dest[target] {
				damage[target] += 2
			}

			events = append(
				events,
				Event{Kind: "strike", Player: i, Position: p, Text: a.Direction},
			)
		case "guard", "rest", "wait":
			events = append(events, Event{Kind: a.Kind, Player: i, Position: dest[i], Text: ""})
		}
	}

	for i, hit := range damage {
		next.Fighters[i].HP = max(0, next.Fighters[i].HP-hit)
		if hit > 0 {
			events = append(
				events,
				Event{Kind: "damage", Player: i, Position: dest[i], Text: fmt.Sprintf("%d", hit)},
			)
		}
	}

	if len(s.Beacons) > 0 && s.ActiveBeacon >= 0 && s.ActiveBeacon < len(s.Beacons) {
		b := s.Beacons[s.ActiveBeacon]

		inZone := [2]bool{distance(dest[0], b) <= 1, distance(dest[1], b) <= 1}
		if inZone[0] != inZone[1] {
			i := 0
			if inZone[1] {
				i = 1
			}

			next.Fighters[i].Score++
			events = append(events, Event{Kind: "control", Player: i, Position: b, Text: "+1"})
		}
	}

	next.Turn++

	next.StormInset = StormInsetAt(next.Turn)
	for i, f := range next.Fighters {
		if next.StormInset >= 0 && outsideStorm(next, f.Position) {
			next.Fighters[i].HP = max(0, f.HP-2)
			events = append(
				events,
				Event{Kind: "storm", Player: i, Position: f.Position, Text: "2"},
			)
		}
	}

	next.ActiveBeacon = beaconFor(next.Seed, next.Turn, len(next.Beacons))
	finish(&next)

	return next, events, nil
}

// Outcome returns a match summary; Winner is -1 for a draw or unfinished game.
func Outcome(s State) Result {
	return Result{
		Seed: s.Seed, Winner: s.Winner, Reason: s.Reason, Turns: s.Turn,
		Scores: [2]int{s.Fighters[0].Score, s.Fighters[1].Score},
	}
}

func finish(s *State) {
	dead := [2]bool{s.Fighters[0].HP <= 0, s.Fighters[1].HP <= 0}
	if dead[0] || dead[1] {
		s.Finished, s.Winner = true, -1
		if dead[0] && dead[1] {
			s.Reason = "double_ko"
			return
		}

		if dead[0] {
			s.Winner = 1
		} else {
			s.Winner = 0
		}

		s.Reason = "ko"

		return
	}

	if s.Turn < s.MaxTurns {
		return
	}

	s.Finished, s.Winner = true, -1

	s.Reason = "draw"
	if s.Fighters[0].Score != s.Fighters[1].Score {
		if s.Fighters[0].Score > s.Fighters[1].Score {
			s.Winner = 0
		} else {
			s.Winner = 1
		}

		s.Reason = "score"
	} else if s.Fighters[0].HP != s.Fighters[1].HP {
		if s.Fighters[0].HP > s.Fighters[1].HP {
			s.Winner = 0
		} else {
			s.Winner = 1
		}

		s.Reason = "hp"
	}
}

func clone(s State) State {
	s.Walls = append([]Point(nil), s.Walls...)
	s.Beacons = append([]Point(nil), s.Beacons...)

	return s
}

func add(a, b Point) Point    { return Point{X: a.X + b.X, Y: a.Y + b.Y} }
func distance(a, b Point) int { return abs(a.X-b.X) + abs(a.Y-b.Y) }
func abs(n int) int {
	if n < 0 {
		return -n
	}

	return n
}

func actionCost(kind string) int {
	switch kind {
	case "dash", "shoot":
		return 2
	case "strike", "guard":
		return 1
	default:
		return 0
	}
}

func beaconFor(seed int64, turn, count int) int {
	if count == 0 {
		return -1
	}

	offset := seed % int64(count)
	if offset < 0 {
		offset += int64(count)
	}

	return (int(offset) + turn/12) % count
}

// StormInsetAt returns the outermost unsafe layer after turn resolved rounds.
// A negative value means that the storm has yet to start.
func StormInsetAt(turn int) int {
	if turn < 30 {
		return -1
	}

	return min(2, (turn-30)/15)
}

func outsideStorm(s State, p Point) bool {
	return p.X <= s.StormInset || p.Y <= s.StormInset || p.X >= s.Width-1-s.StormInset ||
		p.Y >= s.Height-1-s.StormInset
}

func walkable(s State, p Point) bool {
	if p.X < 0 || p.Y < 0 || p.X >= s.Width || p.Y >= s.Height {
		return false
	}

	for _, w := range s.Walls {
		if w == p {
			return false
		}
	}

	return true
}

func connected(s State) bool {
	seen := map[Point]bool{s.Fighters[0].Position: true}

	queue := []Point{s.Fighters[0].Position}
	for head := 0; head < len(queue); head++ {
		for _, d := range directions {
			p := add(queue[head], d)
			if !seen[p] && walkable(s, p) {
				seen[p] = true
				queue = append(queue, p)
			}
		}
	}

	return len(seen) == s.Width*s.Height-len(s.Walls)
}
