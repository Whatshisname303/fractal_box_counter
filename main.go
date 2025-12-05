package main

import rl "github.com/gen2brain/raylib-go/raylib"

import "math"

func drawGenerator() {
	x := int32(rl.GetScreenWidth() / 2)
	y := int32(rl.GetScreenHeight() / 2)

	var length float64 = 100
	triangleHeight := int32(math.Sqrt(math.Pow(length, 2) - math.Pow(length/2, 2)))
	// space := 1
	lineColor := rl.Color{100, 40, 40, 255}

	w := int32(length)
	h := int32(triangleHeight)
	w2 := w / 2

	// draw a triangle
	for i := 0; i < 1; i++ {
		rl.DrawLine(100, 100, 300, 100, lineColor)
		rl.DrawLine(100, 100, 400, 200, lineColor)
		rl.DrawLine(0, 0, 150, 150, lineColor)

		rl.DrawLine(200, 200, 250, 200, lineColor)
		rl.DrawLine(200, 200, 200, 250, lineColor)
		rl.DrawLine(250, 250, 250, 200, lineColor)
		rl.DrawLine(250, 250, 200, 250, lineColor)

		rl.DrawLine(x, y, x+w, y, lineColor)
		rl.DrawLine(x, y, x+w2, y+h, lineColor)
		rl.DrawLine(x+w2, y+h, x+w, y, lineColor)
	}
}

type Vec2 struct {
	x, y float64
}

func (self *Vec2) transform(mat Matrix) Vec2 {
	return Vec2{
		self.x*mat.a + self.y*mat.b + mat.c,
		self.x*mat.d + self.y*mat.e + mat.f,
	}
}

// e, f for translation
type Matrix struct {
	a, b, c float64
	d, e, f float64
}

type Line struct {
	p1, p2 Vec2
}

func (self *Line) transform(mat Matrix) Line {
	return Line{self.p1.transform(mat), self.p2.transform(mat)}
}

type FractalDescription struct {
	lines []Line
}

// might be significant performance gain to pass preallocated buffer
func sierpinskiTriangle(baseLength float64, level int) []Line {
	w := baseLength * math.Pow(2, float64(level))
	w2 := w / 2
	h := math.Sqrt(math.Pow(w, 2) - math.Pow(w2, 2))

	tMat := Matrix{1, 0, w2, 0, 1, h}
	brMat := Matrix{1, 0, w, 0, 1, 0}
	// already known Sierpinski S is 2 and M is 3
	if level == 0 {
		// some comptime code would be cool here to calculate values
		// I have no clue why I need to double each value
		return []Line{
			{Vec2{0, 0}, Vec2{w * 2, 0}},
			{Vec2{0, 0}, Vec2{w2 * 2, h * 2}},
			{Vec2{w * 2, 0}, Vec2{w2 * 2, h * 2}},
		}
	} else {
		out := []Line{}
		base := sierpinskiTriangle(baseLength, level-1)
		for _, subline := range base {
			out = append(out, subline)
			out = append(out, subline.transform(tMat))
			out = append(out, subline.transform(brMat))
		}
		// the optimized version of this has a preallocated buffer
		// with n elements, loops through each element, and puts
		// a copy at t and br
		// although it might be hard to handle the recursion
		return out
	}
}

// this current solution gets really nasty with O(S^M)
// the base element always gets added at (0, 0)
// then it gets moved to the next layer at whatever coords
// then it gets moved again once the next layer up is moved
// so each triangle in the sierpinski triangle gets moved
// 1 time for each level
// number of triangles is 3^N
// n = 0 gives 1 moves
// n = 1 gives 3 moves
// n = 2 gives 6 + 6 + 6 = 18 moves
// n = 3 gives (18+9) + (18+9) + (18+9) = 27 * 3 = 81 moves
// n = 4 gives (81+27) + (81+27) + (81+27) = 324 moves
// number of moves is 3 * (F(n-1)+3^n)
// so the matrix multiplication will get bad fast
//
// another solution could be to pass down the matrix
// so that each move only happens once
// although it seems like it might not save much performance
// since drawing the shapes already scales so fast
// so will probably stick with the simpler solution for now
// since rendering will be the bottleneck before matrix math

func renderFractal(fractal FractalDescription) {
	color := rl.Color{100, 220, 30, 255}
	for _, line := range fractal.lines {
		rl.DrawLine(int32(line.p1.x)+10, int32(line.p1.y)+10, int32(line.p2.x)+10, int32(line.p2.y)+10, color)
	}
}

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable)

	rl.InitWindow(800, 450, "raylib [core] example - basic window")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	mySierpinski := FractalDescription{sierpinskiTriangle(1, 9)}

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()

		rl.ClearBackground(rl.RayWhite)

		// drawGenerator()
		renderFractal(mySierpinski)

		rl.EndDrawing()
	}
}
