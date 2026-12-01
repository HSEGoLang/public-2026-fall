//go:build !change

// Package game defines the trusted, deterministic rules and public bot contract.
package game

import "context"

const Version = "gopher-arena-v2"

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Fighter struct {
	Position Point `json:"position"`
	HP       int   `json:"hp"`
	Energy   int   `json:"energy"`
	Score    int   `json:"score"`
}

type State struct {
	Version      string     `json:"version"`
	Seed         int64      `json:"seed"`
	Turn         int        `json:"turn"`
	MaxTurns     int        `json:"max_turns"`
	Width        int        `json:"width"`
	Height       int        `json:"height"`
	Walls        []Point    `json:"walls"`
	Beacons      []Point    `json:"beacons"`
	ActiveBeacon int        `json:"active_beacon"`
	Fighters     [2]Fighter `json:"fighters"`
	StormInset   int        `json:"storm_inset"`
	Finished     bool       `json:"finished"`
	Winner       int        `json:"winner"`
	Reason       string     `json:"reason,omitempty"`
}

type Action struct {
	Kind      string `json:"kind"`
	Direction string `json:"direction,omitempty"`
}

type Observation struct {
	Player int   `json:"player"`
	State  State `json:"state"`
}

type Bot interface {
	Decide(context.Context, Observation) (Action, error)
}

type Factory func() Bot

type Job struct {
	ID   int
	Seed int64
	Bots [2]Factory
}

type Result struct {
	ID     int    `json:"id"`
	Seed   int64  `json:"seed"`
	Winner int    `json:"winner"`
	Reason string `json:"reason"`
	Turns  int    `json:"turns"`
	Scores [2]int `json:"scores"`
}

// Simulator implementations must respect cancellation and finish all their work
// before returning. A local in-process simulator accepts trusted bots only.
type Simulator interface {
	Play(context.Context, Job) (Result, error)
}

type Event struct {
	Kind     string `json:"kind"`
	Player   int    `json:"player"`
	Position Point  `json:"position"`
	Text     string `json:"text"`
}

type Frame struct {
	State   State     `json:"state"`
	Actions [2]Action `json:"actions"`
	Events  []Event   `json:"events"`
}

type Replay struct {
	Version   string    `json:"version"`
	Names     [2]string `json:"names"`
	BotHashes [2]string `json:"bot_hashes,omitempty"`
	Frames    []Frame   `json:"frames"`
	Result    Result    `json:"result"`
}
