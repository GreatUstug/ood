package systems

import (
	"L8/domain"
	"L8/systems/energy"
	"L8/systems/hunt"
	"L8/systems/live"
	"L8/systems/movement"
)

func Step(s *domain.Simulation, dt float64) {
	energy.Photosynthesis(s, dt)
	energy.Metabolism(s, dt)
	s.Index.Rebuild(s.World)
	hunt.Flee(s, dt)
	hunt.Steering(s, dt)
	movement.Movement(s, dt)
	s.Index.Rebuild(s.World)
	hunt.Feeding(s, dt)
	live.Reproduction(s, dt)
	energy.Death(s)
	s.World.Flush()
	s.Time += dt
}
