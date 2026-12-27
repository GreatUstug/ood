package components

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
	Hunger       float64
}

type Flee struct {
	DetectRadius float64
	Speed        float64
}
