package domain

import "L8/components"

type TemplateConfig struct {
	InitialEnergy      float64
	MaxEnergy          float64
	Metabolism         float64
	PhotosynthesisRate float64
	MovementSpeed      float64
	EnergyPerMeter     float64
	Diet               components.Diet
	Flee               *components.Flee
	Reproduction       components.Reproduction
	Renderable         components.Renderable
	PoisonStrength     float64
	PoisonResistance   float64
}

type Config struct {
	WanderInterval          float64 // секунд между сменами направления
	FoodDistanceBias        float64 // метры, добавляемые к расстоянию при оценке пищи
	MaxPredictTime          float64 // секунд упреждения при преследовании
	WorldWidth, WorldHeight float64
	DT                      float64
	CellSize                float64
	MutationChance          float64
	Plant                   TemplateConfig
	Herbivore               TemplateConfig
	Predator                TemplateConfig
	MutationMoveSpeed       float64
	MutationEnergyPerMeter  float64
	ExtraMutationChance     float64
	MutationDelta           float64
	MutationDiet            components.Diet
	MutationPoisonChance    float64
	MutationPoisonStrength  float64
	MutationResistChance    float64
	MutationResistLevel     float64
}

func DefaultConfig() Config {
	return Config{
		WanderInterval:         2,
		FoodDistanceBias:       20,
		MaxPredictTime:         1,
		WorldWidth:             1000,
		WorldHeight:            1000,
		DT:                     1.0 / 30.0,
		CellSize:               50,
		MutationChance:         0.05,
		MutationMoveSpeed:      20,
		MutationEnergyPerMeter: 0.1,
		ExtraMutationChance:    0.1,
		MutationDelta:          0.2,
		MutationDiet:           components.Diet{Plant: true, DetectRadius: 60, EatRadius: 25, EatRate: 5},
		MutationPoisonChance:   0.2,
		MutationPoisonStrength: 5,
		MutationResistChance:   0.2,
		MutationResistLevel:    0.4,
		Plant: TemplateConfig{
			InitialEnergy:      30,
			MaxEnergy:          100,
			Metabolism:         1,
			PhotosynthesisRate: 5,
			Reproduction: components.Reproduction{
				Threshold:          0.7,
				Interval:           15,
				OffspringCount:     2,
				EnergyPerOffspring: 20,
				Mode:               components.ReproduceByDivision,
				MinDistance:        20,
			},
			Renderable: components.Renderable{Shape: components.ShapeTriangle, Size: 12, Color: components.Color{0, 180, 0}},
		},
		Herbivore: TemplateConfig{
			InitialEnergy:  500,
			MaxEnergy:      1000,
			Metabolism:     2,
			MovementSpeed:  40,
			EnergyPerMeter: 0.1,
			Diet:           components.Diet{Plant: true, DetectRadius: 150, EatRadius: 10, EatRate: 20, Hunger: 0.8},
			Flee:           &components.Flee{DetectRadius: 120, Speed: 60},
			Reproduction: components.Reproduction{
				Threshold:          0.7,
				Interval:           8,
				OffspringCount:     1,
				EnergyPerOffspring: 30,
				Mode:               components.ReproduceByBirth,
				MinDistance:        0,
			},
			Renderable: components.Renderable{Shape: components.ShapeSquare, Size: 14, Color: components.Color{220, 200, 0}},
		},
		Predator: TemplateConfig{
			InitialEnergy:  500,
			MaxEnergy:      1000,
			Metabolism:     3,
			MovementSpeed:  70,
			EnergyPerMeter: 0.15,
			Diet:           components.Diet{Animal: true, DetectRadius: 250, EatRadius: 12, EatRate: 25, Hunger: 0.8},
			Reproduction: components.Reproduction{
				Threshold:          0.7,
				Interval:           10,
				OffspringCount:     1,
				EnergyPerOffspring: 40,
				Mode:               components.ReproduceByBirth,
				MinDistance:        0,
			},
			Renderable: components.Renderable{Shape: components.ShapeSquare, Size: 16, Color: components.Color{200, 30, 30}},
		},
	}
}
