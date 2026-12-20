package model

type Position struct{ X, Y float64 }
type Energy struct{ Current, Max float64 }
type Movement struct {
	Speed          float64
	EnergyPerMeter float64
}
type Velocity struct{ VX, VY float64 }
type Metabolism struct{ EnergyPerSecond float64 }
type Photosynthesis struct{ Rate float64 }
type FoodSource struct {
	Plant  bool
	Animal bool
}
type Diet struct {
	Plant        bool
	Animal       bool
	DetectRadius float64
	EatRadius    float64
	EatRate      float64
}

type Flee struct {
	DetectRadius float64
	Speed        float64
}

type ReproductionMode int

const (
	ReproduceByDivision ReproductionMode = iota
	ReproduceByBirth
)

type Reproduction struct {
	Threshold          float64 // доля от Max
	Interval           float64 // секунд
	OffspringCount     int
	EnergyPerOffspring float64
	Mode               ReproductionMode
	MinDistance        float64
	LastTime           float64
}

type Shape int

const (
	ShapeTriangle Shape = iota
	ShapeSquare
)

type Color struct{ R, G, B uint8 }

type Renderable struct {
	Shape           Shape
	Size            float64
	Color           Color
	HasMovementMark bool
}
