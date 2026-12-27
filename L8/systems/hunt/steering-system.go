package hunt

import (
	"L8/components"
	"L8/domain"
	"L8/ecs"
	"math"
	"reflect"
)

// Steering выбирает направление: голодный идёт к пище, остальные блуждают.
// Убегающих не трогает: у бегства приоритет.
func Steering(s *domain.Simulation, dt float64) {
	entities := s.World.Query(
		reflect.TypeOf(components.Position{}),
		reflect.TypeOf(components.Velocity{}),
		reflect.TypeOf(components.Movement{}),
	)
	for _, e := range entities {
		if ecs.Has[components.Fleeing](s.World, e) && ecs.Has[components.Flee](s.World, e) {
			continue
		}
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

		if isHungry(s, e) {
			if target, found := findFood(s, e, pos); found {
				_ = ecs.Update(s.World, e, chase(s, e, pos, mov.Speed, target))
				ecs.Remove[components.Wander](s.World, e)
				continue
			}
		}
		wander(s, e, vel, mov.Speed)
	}
}

// isHungry: при Diet.Hunger == 0 или без Energy пища нужна всегда.
func isHungry(s *domain.Simulation, e ecs.Entity) bool {
	diet, ok := ecs.Get[components.Diet](s.World, e)
	if !ok {
		return false
	}
	en, ok := ecs.Get[components.Energy](s.World, e)
	if !ok || diet.Hunger <= 0 {
		return true
	}
	return en.Current < diet.Hunger*en.Max
}

// chase возвращает скорость преследования с упреждением.
// В радиусе питания организм держится рядом с целью.
func chase(s *domain.Simulation, e ecs.Entity, pos components.Position, speed float64, target ecs.Entity) components.Velocity {
	diet, _ := ecs.Get[components.Diet](s.World, e)
	tpos, _ := ecs.Get[components.Position](s.World, target)
	tvel, _ := ecs.Get[components.Velocity](s.World, target) // у растений нулевая

	dist := math.Hypot(tpos.X-pos.X, tpos.Y-pos.Y)
	if dist <= diet.EatRadius {
		return limit(tvel.VX, tvel.VY, speed)
	}

	t := 0.0
	if speed > 0 {
		t = math.Min(dist/speed, s.Cfg.MaxPredictTime)
	}
	aimX := math.Max(0, math.Min(s.Cfg.WorldWidth, tpos.X+tvel.VX*t))
	aimY := math.Max(0, math.Min(s.Cfg.WorldHeight, tpos.Y+tvel.VY*t))

	dx, dy := aimX-pos.X, aimY-pos.Y
	length := math.Hypot(dx, dy)
	if length == 0 {
		return components.Velocity{}
	}
	return components.Velocity{VX: dx / length * speed, VY: dy / length * speed}
}

func limit(vx, vy, speed float64) components.Velocity {
	if l := math.Hypot(vx, vy); l > speed {
		vx, vy = vx/l*speed, vy/l*speed
	}
	return components.Velocity{VX: vx, VY: vy}
}

// wander меняет случайное направление раз в WanderInterval.
func wander(s *domain.Simulation, e ecs.Entity, vel components.Velocity, speed float64) {
	w, has := ecs.Get[components.Wander](s.World, e)
	if has && s.Time < w.Until && (vel.VX != 0 || vel.VY != 0) {
		return
	}

	angle := s.Rand.Float64() * 2 * math.Pi
	_ = ecs.Update(s.World, e, components.Velocity{
		VX: math.Cos(angle) * speed,
		VY: math.Sin(angle) * speed,
	})

	next := components.Wander{Until: s.Time + s.Cfg.WanderInterval}
	if has {
		_ = ecs.Update(s.World, e, next)
	} else {
		_ = ecs.Add(s.World, e, next)
	}
}

// findFood выбирает самую выгодную пищу: энергия цели на единицу расстояния.
func findFood(s *domain.Simulation, eater ecs.Entity, pos components.Position) (ecs.Entity, bool) {
	diet, ok := ecs.Get[components.Diet](s.World, eater)
	if !ok {
		return 0, false
	}
	candidates := s.Index.QueryRadius(s.World, pos.X, pos.Y, diet.DetectRadius, eater)
	var best ecs.Entity
	bestScore := 0.0
	for _, other := range candidates {
		if !canEat(s, eater, other) || avoidsPoison(s, eater, other) {
			continue
		}
		opos, ok := ecs.Get[components.Position](s.World, other)
		if !ok {
			continue
		}
		value := 1.0
		if en, ok := ecs.Get[components.Energy](s.World, other); ok {
			value = en.Current
		}
		score := value / (math.Hypot(opos.X-pos.X, opos.Y-pos.Y) + s.Cfg.FoodDistanceBias)
		if score > bestScore {
			bestScore = score
			best = other
		}
	}
	return best, best != 0
}
