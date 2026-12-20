package hunt

import (
	"L8/ecs"
	"L8/model"
	"math"
	"reflect"
)

// Steering выбирает направление движения для тех, кто не убегает.
// Если Velocity уже ненулевой (Flee выставил), система не трогает сущность.
// Иначе: ищем подходящую пищу в радиусе обнаружения; если нашли —
// движемся к ближайшей; если нет — случайное блуждание с периодической сменой направления.
func Steering(s *model.Simulation, dt float64) {
	entities := s.World.Query(
		reflect.TypeOf(model.Position{}),
		reflect.TypeOf(model.Velocity{}),
		reflect.TypeOf(model.Movement{}),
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
		mov, ok := ecs.Get[model.Movement](s.World, e)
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
			tpos, _ := ecs.Get[model.Position](s.World, target)
			dx := tpos.X - pos.X
			dy := tpos.Y - pos.Y
			length := math.Hypot(dx, dy)
			if length > 0 {
				vel = model.Velocity{
					VX: dx / length * mov.Speed,
					VY: dy / length * mov.Speed,
				}
				_ = ecs.Update(s.World, e, vel)
			}
			continue
		}

		// Случайное блуждание: направление меняется периодически.
		angle := s.Rand.Float64() * 2 * math.Pi
		vel = model.Velocity{
			VX: math.Cos(angle) * mov.Speed,
			VY: math.Sin(angle) * mov.Speed,
		}
		_ = ecs.Update(s.World, e, vel)
	}
}

// findFood ищет ближайшую подходящую пищу в радиусе обнаружения.
func findFood(s *model.Simulation, eater ecs.Entity, pos model.Position) (ecs.Entity, bool) {
	diet, ok := ecs.Get[model.Diet](s.World, eater)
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
		opos, ok := ecs.Get[model.Position](s.World, other)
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
