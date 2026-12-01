//go:build !change

package game

import (
	"reflect"
	"testing"
)

func arena() State {
	s := New(0)
	s.Walls = nil

	return s
}
func waitPair() [2]Action { return [2]Action{{Kind: "wait"}, {Kind: "wait"}} }
func step(t *testing.T, s State, pair [2]Action) State {
	t.Helper()

	next, _, err := Step(s, pair)
	if err != nil {
		t.Fatal(err)
	}

	return next
}

func TestNewDeterministicConnectedAndMirrored(t *testing.T) {
	for seed := int64(-20); seed < 100; seed++ {
		s := New(seed)
		if !reflect.DeepEqual(s, New(seed)) {
			t.Fatalf("seed %d not reproducible", seed)
		}

		if !connected(s) {
			t.Fatalf("seed %d disconnected", seed)
		}

		if s.Width != 11 || s.Height != 11 || s.MaxTurns != 120 || s.StormInset != -1 {
			t.Fatalf("bad initial state: %+v", s)
		}

		walls := map[Point]bool{}
		for _, p := range s.Walls {
			walls[p] = true
		}

		for _, p := range s.Walls {
			if !walls[Point{X: s.Width - 1 - p.X, Y: p.Y}] {
				t.Fatalf("seed %d wall %+v has no mirror", seed, p)
			}
		}

		for _, f := range s.Fighters {
			if !walkable(s, f.Position) || f.HP != 12 || f.Energy != 4 {
				t.Fatalf("bad fighter: %+v", f)
			}
		}

		for _, b := range s.Beacons {
			if !walkable(s, b) {
				t.Fatal("blocked beacon")
			}
		}
	}

	if reflect.DeepEqual(New(1).Walls, New(2).Walls) {
		t.Fatal("different seeds should vary the map")
	}
}

func TestValidSeparatesProtocolAndSituationalLegality(t *testing.T) {
	for _, a := range []Action{{Kind: "wait"}, {Kind: "rest"}, {Kind: "guard"}, {Kind: "dash", Direction: "up"}, {Kind: "shoot", Direction: "right"}} {
		if !Valid(a) {
			t.Fatalf("valid action rejected: %+v", a)
		}
	}

	for _, a := range []Action{{}, {Kind: "teleport"}, {Kind: "move"}, {Kind: "move", Direction: "north"}, {Kind: "guard", Direction: "left"}} {
		if Valid(a) {
			t.Fatalf("invalid action accepted: %+v", a)
		}

		s := arena()
		pair := waitPair()

		pair[0] = a
		if _, _, err := Step(s, pair); err == nil {
			t.Fatalf("expected error: %+v", a)
		}
	}

	s := arena()
	s.Fighters[0].Energy = 0
	pair := waitPair()
	pair[0] = Action{Kind: "shoot", Direction: "right"}

	next := step(t, s, pair)
	if next.Fighters[0].Energy != 0 || next.Fighters[1].HP != 12 {
		t.Fatal("unaffordable shot should wait")
	}
}

func TestSimultaneousLethalShots(t *testing.T) {
	s := arena()
	s.Fighters[0].Position, s.Fighters[1].Position = Point{X: 3, Y: 5}, Point{X: 7, Y: 5}
	s.Fighters[0].HP, s.Fighters[1].HP = 3, 3

	next := step(
		t,
		s,
		[2]Action{{Kind: "shoot", Direction: "right"}, {Kind: "shoot", Direction: "left"}},
	)
	if next.Fighters[0].HP != 0 || next.Fighters[1].HP != 0 || !next.Finished ||
		next.Winner != -1 ||
		next.Reason != "double_ko" {
		t.Fatalf("second attack must survive first lethal hit: %+v", next)
	}
}

func TestMovementResolvesBeforeAttacks(t *testing.T) {
	s := arena()
	s.Fighters[0].Position, s.Fighters[1].Position = Point{X: 3, Y: 5}, Point{X: 6, Y: 5}

	next := step(
		t,
		s,
		[2]Action{{Kind: "shoot", Direction: "right"}, {Kind: "move", Direction: "up"}},
	)
	if next.Fighters[1].HP != 12 {
		t.Fatal("fighter that dodged before shooting must be safe")
	}

	s.Fighters[1].Position = Point{X: 6, Y: 4}

	next = step(
		t,
		s,
		[2]Action{{Kind: "shoot", Direction: "right"}, {Kind: "move", Direction: "down"}},
	)
	if next.Fighters[1].HP != 9 {
		t.Fatal("fighter entering shot lane must take damage")
	}
}

func TestCollisionsCancelBothMoves(t *testing.T) {
	for _, positions := range [][2]Point{{{X: 4, Y: 5}, {X: 6, Y: 5}}, {{X: 4, Y: 5}, {X: 5, Y: 5}}} {
		s := arena()
		s.Fighters[0].Position, s.Fighters[1].Position = positions[0], positions[1]

		next := step(
			t,
			s,
			[2]Action{{Kind: "move", Direction: "right"}, {Kind: "move", Direction: "left"}},
		)
		if next.Fighters[0].Position != positions[0] || next.Fighters[1].Position != positions[1] {
			t.Fatalf("collision was resolved by player order: %+v", next.Fighters)
		}
	}

	s := arena()
	s.Fighters[0].Position, s.Fighters[1].Position = Point{X: 3, Y: 5}, Point{X: 5, Y: 5}

	next := step(t, s, [2]Action{{Kind: "dash", Direction: "right"}, {Kind: "wait"}})
	if next.Fighters[0].Position != s.Fighters[0].Position || next.Fighters[0].Energy != 2 {
		t.Fatal("colliding dash cancels movement but spends its energy")
	}
}

func TestDashCannotCrossWallOrBoundary(t *testing.T) {
	for _, wall := range []Point{{X: 2, Y: 5}, {X: 3, Y: 5}} {
		s := arena()
		s.Walls = []Point{wall}
		pair := waitPair()
		pair[0] = Action{Kind: "dash", Direction: "right"}

		next := step(t, s, pair)
		if next.Fighters[0].Position != s.Fighters[0].Position || next.Fighters[0].Energy != 4 {
			t.Fatal("blocked dash must wait without spending energy")
		}
	}

	s := arena()
	s.Fighters[0].Position = Point{X: 0, Y: 5}
	pair := waitPair()

	pair[0] = Action{Kind: "move", Direction: "left"}
	if next := step(t, s, pair); next.Fighters[0].Position.X != 0 {
		t.Fatal("movement crossed boundary")
	}
}

func TestGuardReducesShotButNotStrike(t *testing.T) {
	s := arena()

	s.Fighters[0].Position, s.Fighters[1].Position = Point{X: 4, Y: 5}, Point{X: 5, Y: 5}
	for _, tc := range []struct {
		kind   string
		damage int
	}{{"shoot", 1}, {"strike", 2}} {
		next := step(t, s, [2]Action{{Kind: "guard"}, {Kind: tc.kind, Direction: "left"}})
		if next.Fighters[0].HP != 12-tc.damage || next.Fighters[0].Energy != 3 {
			t.Fatalf("bad guard against %s: %+v", tc.kind, next.Fighters[0])
		}
	}
}

func TestShotRangeAndWall(t *testing.T) {
	for _, tc := range []struct {
		enemyX int
		wall   bool
		hp     int
	}{{7, false, 9}, {8, false, 12}, {7, true, 12}} {
		s := arena()

		s.Fighters[0].Position, s.Fighters[1].Position = Point{
			X: 3,
			Y: 5,
		}, Point{
			X: tc.enemyX,
			Y: 5,
		}
		if tc.wall {
			s.Walls = []Point{{X: 5, Y: 5}}
		}

		pair := waitPair()
		pair[0] = Action{Kind: "shoot", Direction: "right"}

		next := step(t, s, pair)
		if next.Fighters[1].HP != tc.hp || next.Fighters[0].Energy != 2 {
			t.Fatalf("range/wall rule: %+v", next.Fighters)
		}
	}
}

func TestBeaconControlAndRotation(t *testing.T) {
	s := arena()
	s.Fighters[0].Position = Point{X: 5, Y: 2}

	next := step(t, s, waitPair())
	if next.Fighters[0].Score != 1 {
		t.Fatal("Manhattan radius 1 should control")
	}

	s.Fighters[1].Position = Point{X: 6, Y: 3}

	next = step(t, s, waitPair())
	if next.Fighters[0].Score != 0 || next.Fighters[1].Score != 0 {
		t.Fatal("contested beacon must not score")
	}

	for _, seed := range []int64{-4, -1, 0, 1, 5} {
		s = New(seed)

		initial := s.ActiveBeacon
		for range 11 {
			s = step(t, s, waitPair())
		}

		if s.ActiveBeacon != initial {
			t.Fatal("beacon rotated before 12 resolved rounds")
		}

		s = step(t, s, waitPair())
		if s.ActiveBeacon != (initial+1)%3 {
			t.Fatal("beacon must rotate after round 12")
		}
	}
}

func TestStormThresholds(t *testing.T) {
	for _, tc := range []struct{ turn, x, inset, hp int }{
		{28, 0, -1, 12},
		{29, 0, 0, 10},
		{29, 1, 0, 12},
		{43, 1, 0, 12},
		{44, 1, 1, 10},
		{44, 2, 1, 12},
		{58, 2, 1, 12},
		{59, 2, 2, 10},
		{59, 3, 2, 12},
		{119, 3, 2, 12},
	} {
		s := arena()
		s.Turn = tc.turn
		s.Fighters[0].Position = Point{X: tc.x, Y: 5}

		next := step(t, s, waitPair())
		if next.StormInset != tc.inset || next.Fighters[0].HP != tc.hp {
			t.Fatalf(
				"turn %d x %d: inset %d hp %d",
				tc.turn,
				tc.x,
				next.StormInset,
				next.Fighters[0].HP,
			)
		}
	}
}

func TestLimitTiebreakAndKO(t *testing.T) {
	for _, tc := range []struct {
		scores [2]int
		hp     [2]int
		winner int
		reason string
	}{
		{[2]int{5, 4}, [2]int{1, 12}, 0, "score"},
		{[2]int{5, 5}, [2]int{10, 12}, 1, "hp"},
		{[2]int{5, 5}, [2]int{12, 12}, -1, "draw"},
		{[2]int{5, 0}, [2]int{0, 12}, 1, "ko"},
	} {
		s := arena()
		s.Turn = 119

		s.Fighters[0].Position, s.Fighters[1].Position = Point{X: 4, Y: 4}, Point{X: 6, Y: 6}
		for i := range s.Fighters {
			s.Fighters[i].Score = tc.scores[i]
			s.Fighters[i].HP = tc.hp[i]
		}

		next := step(t, s, waitPair())
		if !next.Finished || next.Winner != tc.winner || next.Reason != tc.reason {
			t.Fatalf("bad result: %+v", Outcome(next))
		}

		if _, _, err := Step(next, waitPair()); err == nil {
			t.Fatal("finished match must reject another step")
		}
	}
}

func TestSnapshotsOwnSlices(t *testing.T) {
	s := New(42)
	initial := clone(s)
	o := Observe(s, 0)
	o.State.Walls[0].X = 99
	o.State.Beacons[0].X = 99

	if !reflect.DeepEqual(s, initial) {
		t.Fatal("observation mutated engine state")
	}

	next := step(t, s, waitPair())
	next.Walls[0].X = 88
	next.Beacons[0].X = 88

	if !reflect.DeepEqual(s, initial) {
		t.Fatal("next state mutated previous state")
	}
}

func mirror(s State) State {
	s = clone(s)
	for i := range s.Walls {
		s.Walls[i].X = s.Width - 1 - s.Walls[i].X
	}

	for i := range s.Beacons {
		s.Beacons[i].X = s.Width - 1 - s.Beacons[i].X
	}

	s.Fighters[0], s.Fighters[1] = s.Fighters[1], s.Fighters[0]
	for i := range s.Fighters {
		s.Fighters[i].Position.X = s.Width - 1 - s.Fighters[i].Position.X
	}

	if s.Winner >= 0 {
		s.Winner = 1 - s.Winner
	}

	return s
}

func mirrorAction(a Action) Action {
	switch a.Direction {
	case "left":
		a.Direction = "right"
	case "right":
		a.Direction = "left"
	}

	return a
}

func TestPlayerOrderAndMirrorSymmetry(t *testing.T) {
	all := []Action{{Kind: "rest"}, {Kind: "wait"}, {Kind: "guard"}}

	for _, kind := range []string{"move", "dash", "shoot", "strike"} {
		for _, dir := range []string{"up", "down", "left", "right"} {
			all = append(all, Action{Kind: kind, Direction: dir})
		}
	}

	for _, turn := range []int{0, 59, 79, 99, 119} {
		for _, a := range all {
			for _, b := range all {
				s := arena()
				s.Turn = turn
				s.Fighters[0].Position, s.Fighters[1].Position = Point{
					X: 4,
					Y: 5,
				}, Point{
					X: 6,
					Y: 5,
				}
				s.Fighters[0].Energy, s.Fighters[1].Energy = 3, 5
				left := step(t, s, [2]Action{a, b})

				right := step(t, mirror(s), [2]Action{mirrorAction(b), mirrorAction(a)})
				if !reflect.DeepEqual(mirror(left), right) {
					t.Fatalf("asymmetric resolution at turn %d actions %+v %+v", turn, a, b)
				}
			}
		}
	}
}
