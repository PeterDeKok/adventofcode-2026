package main

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/PeterDeKok/adventofcode-2026/lib/draw"
	"github.com/PeterDeKok/adventofcode-2026/lib/geo"
)

type P1Light struct {
	Id    string
	Point geo.Point
	Wires map[string]*P1Light
}

func NewP1Light(id string, point geo.Point, wires ...*P1Light) *P1Light {
	wireMap := make(map[string]*P1Light)
	for _, wire := range wires {
		wireMap[wire.Id] = wire
	}

	return &P1Light{
		Id:    id,
		Point: point,
		Wires: wireMap,
	}
}

func (l P1Light) LogValue() slog.Value {
	return slog.StringValue(l.Id)
}

type P1Net struct {
	Lights  map[string]*P1Light
	Grouped map[int]map[string]*P1Light

	frames *draw.FramesFile
}

func NewP1Net(lights map[string]*P1Light) *P1Net {
	if lights == nil {
		lights = map[string]*P1Light{}
	}

	return &P1Net{
		Lights:  lights,
		Grouped: map[int]map[string]*P1Light{0: {}, 1: {}, 2: {}, 3: {}, 4: {}},
	}
}

func (n *P1Net) ParseLine(line string) {
	segments := strings.SplitN(line, "-", 2)
	base := segments[0]
	wires := strings.Split(segments[1], ",")

	n.GetOrAddLight(base, wires...)
}

func (n *P1Net) GetOrAddLight(id string, wires ...string) *P1Light {
	light, ok := n.Lights[id]
	if !ok {
		light = NewP1Light(id, geo.P(0, 0))
		n.Lights[id] = light
	}

	for _, wireId := range wires {
		n.Connect(light, n.GetOrAddLight(wireId))
	}

	return light
}

func (n *P1Net) Connect(base *P1Light, target *P1Light) {
	delete(n.Grouped[len(base.Wires)], base.Id)
	base.Wires[target.Id] = target
	n.Grouped[len(base.Wires)][base.Id] = base

	delete(n.Grouped[len(target.Wires)], target.Id)
	target.Wires[base.Id] = base
	n.Grouped[len(target.Wires)][target.Id] = target
}

func (n *P1Net) AssertGroups() error {
	if len(n.Grouped[0]) > 0 {
		return fmt.Errorf("expected no orphaned lights")
	}

	if len(n.Grouped[1]) > 0 {
		return fmt.Errorf("expected no singular connected lights")
	}

	if len(n.Grouped[2]) != 4 {
		return fmt.Errorf("expected 4 corners")
	}

	if len(n.Grouped[3]) == 0 || len(n.Grouped[3])%2 != 0 {
		return fmt.Errorf("expected even number of edge lights")
	}

	if len(n.Grouped[4])%2 != 1 {
		return fmt.Errorf("expected odd number of fully contained lights")
	}

	return nil
}
