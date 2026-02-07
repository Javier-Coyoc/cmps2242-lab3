package main

import (
	"math"
	"testing"
)

const tol = 1e-9

// Rectangle area & perim test
func TestRectangleArea(t *testing.T) {
	tests := []struct {
		name   string
		width  float64
		height float64
		want   float64
	}{
		{name: "5x10 rectangle", width: 5, height: 10, want: 50},
		{name: "4x4 rectangle", width: 4, height: 4, want: 16},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Rectangle{tt.width, tt.height}
			got := r.Area()
			if got != tt.want {
				t.Errorf("Rectangle.Area() = %v, want %v", got, tt.want)
			}
		})

	}
}

func TestRectanglePerim(t *testing.T) {
	tests := []struct {
		name   string
		width  float64
		height float64
		want   float64
	}{
		{name: "5x10 rectangle", width: 5, height: 10, want: 30},
		{name: "4x4 rectangle", width: 4, height: 3, want: 14},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Rectangle{tt.width, tt.height}
			got := r.Perimeter()
			if got != tt.want {
				t.Errorf("Rectangle.Perimeter() = %v, want %v", got, tt.want)
			}
		})

	}
}

// Circle area & perim test
func TestCircleArea(t *testing.T) {
	tests := []struct {
		name   string
		radius float64
		want   float64
	}{
		{name: "radius of 2", radius: 2, want: math.Pi * 2 * 2},
		{name: "radius of 4", radius: 4, want: math.Pi * 4 * 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Circle{tt.radius}
			got := c.Area()
			if math.Abs(got-tt.want) > tol {
				t.Errorf("Circle.Area() = %v, want %v", got, tt.want)
			}
		})
	}
}
func TestCirclePerim(t *testing.T) {
	tests := []struct {
		name   string
		radius float64
		want   float64
	}{
		{"radius 2", 2, 2 * math.Pi * 2},
		{"radius 5", 5, 2 * math.Pi * 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Circle{tt.radius}
			got := c.Perimeter()
			if math.Abs(got-tt.want) > tol {
				t.Errorf("Circle.Perimeter() = %v, want %v", got, tt.want)
			}
		})

	}
}

// Triangle area and perim test
func TestTriangleArea(t *testing.T) {
	tests := []struct {
		name   string
		base   float64
		height float64
		want   float64
	}{
		{"base5 height10", 5, 10, 25},
		{"base4 height3", 4, 3, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tri := Triangle{tt.base, tt.height}
			got := tri.Area()
			if got != tt.want {
				t.Errorf("Triangle.Area() = %v, want %v", got, tt.want)
			}
		})

	}
}

func TestTrianglePerim(t *testing.T) {
	tests := []struct {
		name   string
		base   float64
		height float64
		want   float64
	}{
		{"side 3", 4, 5, 12},
		{"side 5", 2, 3, 6},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tri := Triangle{tt.base, tt.height}
			got := tri.Perimeter()
			if got != tt.want {
				t.Errorf("Triangle.Perimeter() = %v, want %v", got, tt.want)
			}
		})

	}
}

// Scale test functions
func TestRectangleScale(t *testing.T) {
	tests := []struct {
		name   string
		width  float64
		height float64
		factor float64
		wantW  float64
		wantH  float64
	}{
		{name: "scale by 2", width: 2, height: 3, factor: 2, wantW: 4, wantH: 6},
		{name: "scale by 0.5", width: 10, height: 4, factor: 0.5, wantW: 5, wantH: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Rectangle{tt.width, tt.height}
			r.Scale(tt.factor)

			if r.Width != tt.wantW || r.Height != tt.wantH {
				t.Errorf("Rectangle.Scale() got %+v want Width=%v Height=%v", r, tt.wantW, tt.wantH)
			}
		})

	}
}

func TestCircleScale(t *testing.T) {
	tests := []struct {
		name   string
		radius float64
		factor float64
		want   float64
	}{
		{name: "scale by 2", radius: 3, factor: 2, want: 6},
		{name: "scale by 0.5", radius: 8, factor: 0.5, want: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Circle{tt.radius}
			c.Scale(tt.factor)

			if c.Radius != tt.want {
				t.Errorf("Circle.Scale() got %v want %v", c.Radius, tt.want)
			}
		})
	}
}

func TestTriangleScale(t *testing.T) {
	tests := []struct {
		name   string
		base   float64
		height float64
		factor float64
		wantB  float64
		wantH  float64
	}{
		{name: "scale by 2", base: 3, height: 3, factor: 2, wantB: 6, wantH: 6},
		{name: "scale by 0.5", base: 8, height: 8, factor: 0.5, wantB: 4, wantH: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tri := Triangle{tt.base, tt.height}
			tri.Scale(tt.factor)

			if tri.Base != tt.wantB || tri.Height != tt.wantH {
				t.Errorf("Triangle.Scale() got %+v want Base=%v Height=%v",
					tri, tt.wantB, tt.wantH)
			}
		})
	}
}
