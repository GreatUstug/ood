package hunt

import (
	"L8/components"
	"L8/domain"
	"L8/ecs"
	"math"
	"reflect"
)

// Flee уводит организм от угроз. Чем ближе угроза, тем сильнее она влияет.
func Flee(s *domain.Simulation, dt float64) {
	entities := s.World.Query(
		reflect.TypeOf(components.Position{}),
		reflect.TypeOf(components.Flee{}),
		reflect.TypeOf(components.Velocity{}),
	)
	for _, e := range entities {
		pos, ok := ecs.Get[components.Position](s.World, e)
		if !ok {
			continue
		}
		flee, ok := ecs.Get[components.Flee](s.World, e)
		if !ok {
			continue
		}

		candidates := s.Index.QueryRadius(s.World, pos.X, pos.Y, flee.DetectRadius, e)
		var dx, dy float64
		var count int
		nearestDist := math.Inf(1)
		var nearestX, nearestY float64

		for _, other := range candidates {
			if !canEat(s, other, e) {
				continue
			}
			opos, ok := ecs.Get[components.Position](s.World, other)
			if !ok {
				continue
			}
			count++

			awayX, awayY := pos.X-opos.X, pos.Y-opos.Y
			d := math.Hypot(awayX, awayY)
			if d < nearestDist {
				nearestDist = d
				nearestX, nearestY = opos.X, opos.Y
			}
			if d > 0 {
				// единичный вектор от угрозы с весом 1/d
				dx += awayX / (d * d)
				dy += awayY / (d * d)
			}
		}

		if count == 0 {
			calmDown(s, e)
			continue
		}

		// угрозы уравновесили друг друга — уходим от ближайшей
		if math.Hypot(dx, dy) < 1e-12 {
			dx, dy = pos.X-nearestX, pos.Y-nearestY
		}
		if dx == 0 && dy == 0 {
			dx = 1
		}

		length := math.Hypot(dx, dy)
		vel := components.Velocity{
			VX: dx / length * flee.Speed,
			VY: dy / length * flee.Speed,
		}
		if err := ecs.Update(s.World, e, vel); err != nil {
			continue
		}
		if !ecs.Has[components.Fleeing](s.World, e) {
			_ = ecs.Add(s.World, e, components.Fleeing{})
		}
	}
}

// calmDown снимает метку бегства и заставляет выбрать новое направление.
func calmDown(s *domain.Simulation, e ecs.Entity) {
	if !ecs.Has[components.Fleeing](s.World, e) {
		return
	}
	ecs.Remove[components.Fleeing](s.World, e)
	ecs.Remove[components.Wander](s.World, e)
}
