package systems

import (
	"L8/model"
	energy_system "L8/systems/energy-control-system"
	movement_control_system "L8/systems/movement-control-system"
)

func Step(s *model.Simulation, dt float64) {
	energy_system.Photosynthesis(s, dt)
	energy_system.Metabolism(s, dt)
	s.Index.Rebuild(s.World)
	Flee(s, dt)
	Steering(s, dt)
	movement_control_system.Movement(s, dt)
	s.Index.Rebuild(s.World)
	Feeding(s, dt)
	Reproduction(s, dt)
	energy_system.Death(s)
	s.World.Flush()
	s.Time += dt
}
