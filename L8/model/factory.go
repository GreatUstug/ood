package model

import "L8/ecs"

func addCommon(w *ecs.World, e ecs.Entity, x, y float64, t TemplateConfig, food FoodSource) error {
	if err := ecs.Add(w, e, Position{X: x, Y: y}); err != nil {
		return err
	}
	if err := ecs.Add(w, e, Energy{Current: t.InitialEnergy, Max: t.MaxEnergy}); err != nil {
		return err
	}
	if err := ecs.Add(w, e, Metabolism{EnergyPerSecond: t.Metabolism}); err != nil {
		return err
	}
	if err := ecs.Add(w, e, food); err != nil {
		return err
	}
	if t.PhotosynthesisRate > 0 {
		if err := ecs.Add(w, e, Photosynthesis{Rate: t.PhotosynthesisRate}); err != nil {
			return err
		}
	}
	if t.MovementSpeed > 0 {
		if err := ecs.Add(w, e, Movement{Speed: t.MovementSpeed, EnergyPerMeter: t.EnergyPerMeter}); err != nil {
			return err
		}
		if err := ecs.Add(w, e, Velocity{}); err != nil {
			return err
		}
	}
	if t.Diet.Plant || t.Diet.Animal {
		if err := ecs.Add(w, e, t.Diet); err != nil {
			return err
		}
	}
	if t.Flee != nil {
		if err := ecs.Add(w, e, *t.Flee); err != nil {
			return err
		}
	}
	if err := ecs.Add(w, e, t.Reproduction); err != nil {
		return err
	}
	if err := ecs.Add(w, e, t.Renderable); err != nil {
		return err
	}
	return nil
}

func NewPlant(w *ecs.World, cfg Config, x, y float64) (ecs.Entity, error) {
	e := w.CreateEntity()
	err := addCommon(w, e, x, y, cfg.Plant, FoodSource{Plant: true})
	return e, err
}

func NewHerbivore(w *ecs.World, cfg Config, x, y float64) (ecs.Entity, error) {
	e := w.CreateEntity()
	err := addCommon(w, e, x, y, cfg.Herbivore, FoodSource{Animal: true})
	return e, err
}

func NewPredator(w *ecs.World, cfg Config, x, y float64) (ecs.Entity, error) {
	e := w.CreateEntity()
	err := addCommon(w, e, x, y, cfg.Predator, FoodSource{Animal: true})
	return e, err
}
