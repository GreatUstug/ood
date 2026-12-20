package model

type TemplateConfig struct {
	InitialEnergy      float64
	MaxEnergy          float64
	Metabolism         float64
	PhotosynthesisRate float64
	MovementSpeed      float64
	EnergyPerMeter     float64
	Diet               Diet
	Flee               *Flee
	Reproduction       Reproduction
	Renderable         Renderable
}

type Config struct {
	WorldWidth, WorldHeight float64
	DT                      float64
	CellSize                float64
	MutationChance          float64
	Plant                   TemplateConfig
	Herbivore               TemplateConfig
	Predator                TemplateConfig
	MutationMoveSpeed       float64
	MutationEnergyPerMeter  float64
}

func DefaultConfig() Config {
	return Config{
		WorldWidth:             1000,
		WorldHeight:            1000,
		DT:                     1.0 / 30.0,
		CellSize:               50,
		MutationChance:         0.05,
		MutationMoveSpeed:      20,
		MutationEnergyPerMeter: 0.1,
		Plant: TemplateConfig{
			InitialEnergy:      30,
			MaxEnergy:          100,
			Metabolism:         1,
			PhotosynthesisRate: 5,
			Reproduction: Reproduction{
				Threshold:          0.7,
				Interval:           5,
				OffspringCount:     2,
				EnergyPerOffspring: 20,
				Mode:               ReproduceByDivision,
				MinDistance:        20,
			},
			Renderable: Renderable{Shape: ShapeTriangle, Size: 12, Color: Color{0, 180, 0}},
		},
		Herbivore: TemplateConfig{
			InitialEnergy:  50,
			MaxEnergy:      100,
			Metabolism:     2,
			MovementSpeed:  40,
			EnergyPerMeter: 0.1,
			Diet:           Diet{Plant: true, DetectRadius: 150, EatRadius: 10, EatRate: 20},
			Flee:           &Flee{DetectRadius: 120, Speed: 60},
			Reproduction: Reproduction{
				Threshold:          0.7,
				Interval:           8,
				OffspringCount:     1,
				EnergyPerOffspring: 30,
				Mode:               ReproduceByBirth,
				MinDistance:        0,
			},
			Renderable: Renderable{Shape: ShapeSquare, Size: 14, Color: Color{220, 200, 0}},
		},
		Predator: TemplateConfig{
			InitialEnergy:  80,
			MaxEnergy:      150,
			Metabolism:     3,
			MovementSpeed:  50,
			EnergyPerMeter: 0.15,
			Diet:           Diet{Animal: true, DetectRadius: 180, EatRadius: 12, EatRate: 25},
			Reproduction: Reproduction{
				Threshold:          0.7,
				Interval:           10,
				OffspringCount:     1,
				EnergyPerOffspring: 40,
				Mode:               ReproduceByBirth,
				MinDistance:        0,
			},
			Renderable: Renderable{Shape: ShapeSquare, Size: 16, Color: Color{200, 30, 30}},
		},
	}
}
