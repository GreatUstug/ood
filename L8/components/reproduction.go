package components

type ReproductionMode int

const (
	ReproduceByDivision ReproductionMode = iota
	ReproduceByBirth
)

type Reproduction struct {
	Threshold          float64
	Interval           float64
	OffspringCount     int
	EnergyPerOffspring float64
	Mode               ReproductionMode
	MinDistance        float64
	LastTime           float64
}
