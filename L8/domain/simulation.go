package domain

import (
	"L8/ecs"
	"math/rand"
)

type Simulation struct {
	World *ecs.World
	Index *SpatialIndex
	Cfg   Config
	Time  float64
	Rand  *rand.Rand
}

func NewSimulation(cfg Config, rng *rand.Rand) *Simulation {
	if rng == nil {
		rng = rand.New(rand.NewSource(1))
	}
	return &Simulation{
		World: ecs.NewWorld(),
		Index: NewSpatialIndex(cfg.CellSize),
		Cfg:   cfg,
		Time:  0,
		Rand:  rng,
	}
}
