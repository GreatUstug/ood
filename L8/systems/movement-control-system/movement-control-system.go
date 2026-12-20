package movement_control_system

import (
	"L8/ecs"
	"L8/model"
	"math"
	"reflect"
)

func Movement(s *model.Simulation, dt float64) {
	entities := s.World.Query(
		reflect.TypeOf(model.Position{}),
		reflect.TypeOf(model.Velocity{}),
	)
	for _, e := range entities {
		pos, ok := ecs.Get[model.Position](s.World, e)
		if !ok {
			continue
		}
		vel, ok := ecs.Get[model.Velocity](s.World, e)
		if !ok {
			continue
		}

		dx := vel.VX * dt
		dy := vel.VY * dt
		dist := math.Hypot(dx, dy)

		if mov, ok := ecs.Get[model.Movement](s.World, e); ok {
			maxDist := mov.Speed * dt
			if dist > maxDist && dist > 0 {
				scale := maxDist / dist
				dx *= scale
				dy *= scale
				dist = maxDist
			}
			if en, ok := ecs.Get[model.Energy](s.World, e); ok {
				en.Current -= dist * mov.EnergyPerMeter
				if en.Current < 0 {
					en.Current = 0
				}
				if err := ecs.Update(s.World, e, en); err != nil {
					continue
				}
			}
		}

		pos.X += dx
		pos.Y += dy

		if pos.X < 0 {
			pos.X = 0
		}
		if pos.X > s.Cfg.WorldWidth {
			pos.X = s.Cfg.WorldWidth
		}
		if pos.Y < 0 {
			pos.Y = 0
		}
		if pos.Y > s.Cfg.WorldHeight {
			pos.Y = s.Cfg.WorldHeight
		}

		if err := ecs.Update(s.World, e, pos); err != nil {
			continue
		}
	}
}
