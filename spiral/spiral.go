// Write the numbers in a spiral pattern
package spiral

import (
	"math"
)

type Spiral struct {
	// Will hold the numbers from (start) up to (end) arranged in a spiral.
	start   int
	end     int
	numbers [][]int
}

func NewSpiral(start, end int) *Spiral {
	// Constructor for Spiral object. Makes the required space.
	n := end - start + 1
	
	dim := int(math.Ceil(math.Sqrt(float64(n))))

	mySpiral := Spiral{start: start, end: end}
	mySpiral.numbers = make([][]int, dim)
	for i := range dim {
		mySpiral.numbers[i] = make([]int, dim)
	}
	return &mySpiral
}

func (sp *Spiral) FillSpiral() {
	// Fill the Spiral object with the natural numbers.
	dim := len(sp.numbers)
	x := (dim - 1) / 2
	y := x + (dim - 1) % 2
	mover := NewSpiralMove(x, y)
	for i := sp.start; i <= sp.end; i++ {
		sp.numbers[y][x] = i
		x, y = mover.NextMove()
	}
}
