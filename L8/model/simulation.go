package model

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

func (s *Simulation) Step(dt float64) {
	s.photosynthesisSystem(dt)
	s.metabolismSystem(dt)
	s.Index.Rebuild(s.World)
	s.fleeSystem(dt)
	s.steeringSystem(dt)
	s.movementSystem(dt)
	s.Index.Rebuild(s.World)
	s.feedingSystem(dt)
	s.reproductionSystem(dt)
	s.deathSystem(dt)
	s.World.Flush()

	s.Time += dt
}

func (s *Simulation) photosynthesisSystem(dt float64) {}
func (s *Simulation) metabolismSystem(dt float64)     {}
func (s *Simulation) fleeSystem(dt float64)           {}
func (s *Simulation) steeringSystem(dt float64)       {}
func (s *Simulation) movementSystem(dt float64)       {}
func (s *Simulation) feedingSystem(dt float64)        {}
func (s *Simulation) reproductionSystem(dt float64)   {}
func (s *Simulation) deathSystem(dt float64)          {}
