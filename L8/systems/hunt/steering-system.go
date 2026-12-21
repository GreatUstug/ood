package hunt

import (
	"L8/components"
	"L8/ecs"
	"math"
	"reflect"
)

// Steering выбирает направление движения для тех, кто не убегает.
// Если Velocity уже ненулевой (Flee выставил), система не трогает сущность.
// Иначе: ищем подходящую пищу в радиусе обнаружения; если нашли —
// движемся к ближайшей; если нет — случайное блуждание с периодической сменой направления.
func Steering(s *simulation.Simulation, dt float64) {
	entities := s.World.Query(
		reflect.TypeOf(components.Position{}),
		reflect.TypeOf(components.Velocity{}),
		reflect.TypeOf(components.Movement{}),
	)
	for _, e := range entities {
		pos, ok := ecs.Get[components.Position](s.World, e)
		if !ok {
			continue
		}
		vel, ok := ecs.Get[components.Velocity](s.World, e)
		if !ok {
			continue
		}
		mov, ok := ecs.Get[components.Movement](s.World, e)
		if !ok {
			continue
		}

		// Если Flee уже задал направление — не перезаписываем.
		if vel.VX != 0 || vel.VY != 0 {
			continue
		}

		// Ищем пищу.
		target, hasTarget := findFood(s, e, pos)
		if hasTarget {
			tpos, _ := ecs.Get[components.Position](s.World, target)
			dx := tpos.X - pos.X
			dy := tpos.Y - pos.Y
			length := math.Hypot(dx, dy)
			if length > 0 {
				vel = components.Velocity{
					VX: dx / length * mov.Speed,
					VY: dy / length * mov.Speed,
				}
				_ = ecs.Update(s.World, e, vel)
			}
			continue
		}

		// Случайное блуждание: направление меняется периодически.
		angle := s.Rand.Float64() * 2 * math.Pi
		vel = components.Velocity{
			VX: math.Cos(angle) * mov.Speed,
			VY: math.Sin(angle) * mov.Speed,
		}
		_ = ecs.Update(s.World, e, vel)
	}
}

// findFood ищет ближайшую подходящую пищу в радиусе обнаружения.
func findFood(s *simulation.Simulation, eater ecs.Entity, pos components.Position) (ecs.Entity, bool) {
	diet, ok := ecs.Get[components.Diet](s.World, eater)
	if !ok {
		return 0, false
	}
	candidates := s.Index.QueryRadius(s.World, pos.X, pos.Y, diet.DetectRadius, eater)
	var best ecs.Entity
	bestDist := math.Inf(1)
	for _, other := range candidates {
		if !canEat(s, eater, other) {
			continue
		}
		opos, ok := ecs.Get[components.Position](s.World, other)
		if !ok {
			continue
		}
		d := math.Hypot(opos.X-pos.X, opos.Y-pos.Y)
		if d < bestDist {
			bestDist = d
			best = other
		}
	}
	if best == 0 {
		return 0, false
	}
	return best, true
}
