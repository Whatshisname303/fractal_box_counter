package main

import rl "github.com/gen2brain/raylib-go/raylib"

import "math"

var fractalBaseLength float64 = 1

var fractalGenerators = [](func(float64, int) []Line){
	sierpinskiTriangle,
	kochCurve,
}

type Vec2 struct {
	x, y float64
}

func (self Vec2) transform(mat Matrix) Vec2 {
	return Vec2{
		self.x*mat.a + self.y*mat.b + mat.c,
		self.x*mat.d + self.y*mat.e + mat.f,
	}
}

// c, f for translation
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

func (self Line) lenSquared() float64 {
	dx := self.p1.x - self.p2.x
	dy := self.p1.y - self.p2.y
	return dx*dx + dy*dy
}

func lerpVec2(v1 Vec2, v2 Vec2, alpha float64) Vec2 {
	return Vec2{v1.x + (v2.x-v1.x)*alpha, v1.y + (v2.y-v1.y)*alpha}
}

type FractalDescription struct {
	lines []Line
	size  float64
}

// uses a flat buffer, although access elements with +/- x and y values
type Grid struct {
	buf     []int
	rowLen  int
	boxSize float64
}

func (self *Grid) coords(index int) (int, int) {
	indX := index % self.rowLen
	indY := index / self.rowLen
	return indX - self.rowLen/2, indY - self.rowLen/2
}

func (self *Grid) set(x, y, value int) {
	x = x + self.rowLen/2
	y = y + self.rowLen/2
	self.buf[x+y*self.rowLen] = value
}

func (self *Grid) hits() int {
	count := 0
	for _, isHit := range self.buf {
		count += isHit
	}
	return count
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

var sinpiover3 = math.Sin(math.Pi / 3)
var cospiover3 = math.Cos(math.Pi / 3)

func kochCurve(baseLength float64, level int) []Line {
	l := baseLength * math.Pow(3, float64(level))
	h := math.Sqrt(math.Pow(l, 2) - math.Pow(l/2, 2))
	if level == 0 {
		return []Line{
			{Vec2{0, 0}, Vec2{l, 0}},
			{Vec2{l, 0}, Vec2{1.5 * l, h}},
			{Vec2{1.5 * l, h}, Vec2{2 * l, 0}},
			{Vec2{2 * l, 0}, Vec2{3 * l, 0}},
		}
	} else {
		out := []Line{}
		base := kochCurve(baseLength, level-1)
		m1 := Matrix{
			cospiover3, -sinpiover3, l,
			sinpiover3, cospiover3, 0,
		}
		m2 := Matrix{
			cospiover3, sinpiover3, l * 1.5,
			-sinpiover3, cospiover3, l * sinpiover3,
		}
		m3 := Matrix{1, 0, l * 2, 0, 1, 0}
		for _, subline := range base {
			out = append(out, subline)
			out = append(out, subline.transform(m1))
			out = append(out, subline.transform(m2))
			out = append(out, subline.transform(m3))
		}
		return out
	}
}

func generateFractal(generator func(float64, int) []Line, baseLength float64, level int) FractalDescription {
	lines := generator(baseLength, level)
	size := 0.0

	for _, line := range lines {
		size = math.Max(size, line.p1.x)
		size = math.Max(size, line.p2.x)
		size = math.Max(size, line.p1.y)
		size = math.Max(size, line.p2.y)
	}
	return FractalDescription{
		lines: lines,
		size:  size,
	}
}

// this would be a nice thing to do in parallel if it ends up being slow
func calculateBoxes(fractal FractalDescription, boxSize float64) Grid {
	rowLen := int(math.Ceil(fractal.size/boxSize))*2 + 2
	grid := Grid{
		buf:     make([]int, rowLen*rowLen),
		rowLen:  rowLen,
		boxSize: boxSize,
	}

	for _, line := range fractal.lines {
		// this step value is bad
		// also currently doesn't consider box size, just goes by each pixel
		step := 1 / math.Sqrt(line.lenSquared())
		var alpha float64 = 0.0
		for alpha <= 1 {
			point := lerpVec2(line.p1, line.p2, alpha)
			gridX := int(point.x / boxSize)
			gridY := int(point.y / boxSize)
			grid.set(gridX, gridY, 1)
			alpha += step
		}
	}

	return grid
}

func renderFractal(fractal FractalDescription) {
	color := rl.Color{100, 220, 30, 255}
	for _, line := range fractal.lines {
		rl.DrawLine(int32(line.p1.x), int32(line.p1.y), int32(line.p2.x), int32(line.p2.y), color)
	}
}

func renderBoxes(grid Grid) {
	color := rl.Color{40, 50, 80, 255}
	gridMax := int32(grid.rowLen * int(grid.boxSize))

	for i := range grid.rowLen {
		position := int32(i * int(grid.boxSize))
		rl.DrawLine(position, 0, position, gridMax, color)
		rl.DrawLine(0, position, gridMax, position, color)
	}

	for i, box := range grid.buf {
		x, y := grid.coords(i)
		if box != 0 {
			xPos := grid.boxSize*float64(x) + grid.boxSize/2
			yPos := grid.boxSize*float64(y) + grid.boxSize/2
			r := math.Ceil(grid.boxSize / 5)
			rl.DrawCircle(int32(xPos), int32(yPos), float32(r), color)
		}
	}
}

func switchView(generator func(float64, int) []Line, fractalLevel int, boxSize float64) (FractalDescription, Grid) {
	fractal := generateFractal(generator, fractalBaseLength, fractalLevel)
	grid := calculateBoxes(fractal, boxSize)

	println("Created fractal order ", fractalLevel, ", boxes: ", grid.hits())

	return fractal, grid
}

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable)

	rl.InitWindow(800, 450, "raylib [core] example - basic window")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	var boxSize float64 = 20
	var fractalLevel int = 1
	var generatorIndex = 0
	var showFractal = true
	var showGrid = true

	fractal, grid := switchView(fractalGenerators[generatorIndex], fractalLevel, boxSize)

	for !rl.WindowShouldClose() {
		if rl.IsKeyPressed(rl.KeyD) {
			fractalLevel += 1
			fractal, grid = switchView(fractalGenerators[generatorIndex], fractalLevel, boxSize)
		}
		if rl.IsKeyPressed(rl.KeyA) && fractalLevel > 0 {
			fractalLevel -= 1
			fractal, grid = switchView(fractalGenerators[generatorIndex], fractalLevel, boxSize)
		}
		if rl.IsKeyPressed(rl.KeyT) {
			showGrid = !showGrid
		}
		if rl.IsKeyPressed(rl.KeyY) {
			showFractal = !showFractal
		}
		if rl.IsKeyPressed(rl.KeyZ) {
			boxSize *= 2
			fractal, grid = switchView(fractalGenerators[generatorIndex], fractalLevel, boxSize)
		}
		if rl.IsKeyPressed(rl.KeyC) {
			boxSize /= 2
			fractal, grid = switchView(fractalGenerators[generatorIndex], fractalLevel, boxSize)
		}
		if rl.IsKeyPressed(rl.KeySpace) {
			generatorIndex = (generatorIndex + 1) % len(fractalGenerators)
			fractal, grid = switchView(fractalGenerators[generatorIndex], fractalLevel, boxSize)

		}

		rl.BeginDrawing()

		rl.ClearBackground(rl.RayWhite)

		if showGrid {
			renderBoxes(grid)
		}
		if showFractal {
			renderFractal(fractal)
		}

		rl.EndDrawing()
	}
}
