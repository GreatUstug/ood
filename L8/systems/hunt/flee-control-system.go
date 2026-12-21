package hunt

import (
	"L8/components"
	"L8/ecs"
	"math"
	"reflect"
)

func Flee(s *simulation.Simulation, dt float64) {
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
		var sumX, sumY float64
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
			sumX += opos.X
			sumY += opos.Y
			count++

			d := math.Hypot(opos.X-pos.X, opos.Y-pos.Y)
			if d < nearestDist {
				nearestDist = d
				nearestX = opos.X
				nearestY = opos.Y
			}
		}

		if count == 0 {
			continue
		}

		avgX := sumX / float64(count)
		avgY := sumY / float64(count)

		dx := pos.X - avgX
		dy := pos.Y - avgY

		if dx == 0 && dy == 0 {
			dx = pos.X - nearestX
			dy = pos.Y - nearestY
		}
		if dx == 0 && dy == 0 {
			dx = 1
			dy = 0
		}

		length := math.Hypot(dx, dy)
		if length == 0 {
			continue
		}
		dx /= length
		dy /= length

		vel := components.Velocity{
			VX: dx * flee.Speed,
			VY: dy * flee.Speed,
		}
		if err := ecs.Update(s.World, e, vel); err != nil {
			continue
		}
	}
}

func canEat(s *simulation.Simulation, predator, prey ecs.Entity) bool {
	diet, ok := ecs.Get[components.Diet](s.World, predator)
	if !ok {
		return false
	}
	food, ok := ecs.Get[components.FoodSource](s.World, prey)
	if !ok {
		return false
	}
	if diet.Plant && food.Plant {
		return true
	}
	if diet.Animal && food.Animal {
		preyDiet, hasDiet := ecs.Get[components.Diet](s.World, prey)
		if hasDiet && preyDiet.Animal {
			return false
		}
		return true
	}
	return false
}
