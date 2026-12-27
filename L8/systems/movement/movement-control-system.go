package movement

import (
	"L8/components"
	"L8/domain"
	"L8/ecs"
	"math"
	"reflect"
)

var (
	positionType = reflect.TypeOf(components.Position{})
	velocityType = reflect.TypeOf(components.Velocity{})
	movementType = reflect.TypeOf(components.Movement{})
	energyType   = reflect.TypeOf(components.Energy{})
)

func Movement(s *domain.Simulation, dt float64) {
	entities := s.World.Query(positionType, velocityType, movementType, energyType)
	for _, e := range entities {
		pos, ok := ecs.Get[components.Position](s.World, e)
		if !ok {
			continue
		}
		oldPos := pos
		vel, ok := ecs.Get[components.Velocity](s.World, e)
		if !ok {
			continue
		}
		mov, ok := ecs.Get[components.Movement](s.World, e)
		if !ok {
			continue
		}
		en, ok := ecs.Get[components.Energy](s.World, e)
		if !ok {
			continue
		}

		dx := vel.VX * dt
		dy := vel.VY * dt
		if dx == 0 && dy == 0 {
			continue
		}

		dist := math.Hypot(dx, dy)
		maxSpeed := mov.Speed
		if flee, ok := ecs.Get[components.Flee](s.World, e); ok && ecs.Has[components.Fleeing](s.World, e) {
			maxSpeed = flee.Speed
		}
		maxDist := maxSpeed * dt
		if dist > maxDist && dist > 0 {
			scale := maxDist / dist
			dx *= scale
			dy *= scale
			dist = maxDist
		}

		if dist > 0 && mov.EnergyPerMeter > 0 {
			newEnergy := en.Current - dist*mov.EnergyPerMeter
			if newEnergy < 0 {
				newEnergy = 0
			}
			if newEnergy != en.Current {
				en.Current = newEnergy
				_ = ecs.Update(s.World, e, en)
			}
		}

		pos.X += dx
		pos.Y += dy

		velocityChanged := false
		if pos.X < 0 {
			pos.X = 0
			vel.VX = math.Abs(vel.VX)
			velocityChanged = true
		}
		if pos.X > s.Cfg.WorldWidth {
			pos.X = s.Cfg.WorldWidth
			vel.VX = -math.Abs(vel.VX)
			velocityChanged = true
		}
		if pos.Y < 0 {
			pos.Y = 0
			vel.VY = math.Abs(vel.VY)
			velocityChanged = true
		}
		if pos.Y > s.Cfg.WorldHeight {
			pos.Y = s.Cfg.WorldHeight
			vel.VY = -math.Abs(vel.VY)
			velocityChanged = true
		}

		if velocityChanged {
			_ = ecs.Update(s.World, e, vel)
		}
		_ = ecs.Update(s.World, e, pos)
		s.Index.Update(e, oldPos, pos)
	}
}
