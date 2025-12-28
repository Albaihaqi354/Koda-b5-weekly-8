package geometris

var pi float64 = 3.14

type Area interface {
	Ar() float64
}

type Circle struct {
	Radius float64
}

type Rectangle struct {
	Tinggi float64
	Lebar  float64
}

func (c Circle) Ar() float64 {
	return pi * c.Radius * c.Radius
}

func (r Rectangle) Ar() float64 {
	return r.Tinggi * r.Lebar
}

func Kalkulator(areas []Area) float64 {
	total := 0.0
	for _, area := range areas {
		total += area.Ar()
	}
	return total
}
