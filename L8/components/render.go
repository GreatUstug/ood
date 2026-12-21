package components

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
