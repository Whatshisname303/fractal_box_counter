package main

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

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
	order int
}

// uses a flat buffer, although access elements with +/- x and y values
type Grid struct {
	buf     []int
	rowLen  int
	boxSize float64
	hits    int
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

type State struct {
	fractal        FractalDescription
	grid           Grid
	zoom           float64
	offset         Vec2
	generatorIndex int
	showGrid       bool
	showFractal    bool
}

// this is a really stupid solution
// you directly mutate state to set parameters for the new scene
// then call regenerate immediately after to update the rest of the state to match
// I just didn't want to pass around parameters, make more structs, or make helper functions
func (self *State) refresh() {
	self.fractal = generateFractal(fractalGenerators[self.generatorIndex], fractalBaseLength, self.fractal.order)
	self.grid = calculateBoxes(self.fractal, self.grid.boxSize)
	println("Created fractal order ", self.fractal.order, ", boxes: ", self.grid.hits)
}

// might be significant performance gain to pass preallocated buffer
func sierpinskiTriangle(baseLength float64, order int) []Line {
	w := baseLength * math.Pow(2, float64(order))
	w2 := w / 2
	h := math.Sqrt(math.Pow(w, 2) - math.Pow(w2, 2))

	tMat := Matrix{1, 0, w2, 0, 1, h}
	brMat := Matrix{1, 0, w, 0, 1, 0}
	// already known Sierpinski S is 2 and M is 3
	if order == 0 {
		// some comptime code would be cool here to calculate values
		// I have no clue why I need to double each value
		return []Line{
			{Vec2{0, 0}, Vec2{w * 2, 0}},
			{Vec2{0, 0}, Vec2{w2 * 2, h * 2}},
			{Vec2{w * 2, 0}, Vec2{w2 * 2, h * 2}},
		}
	} else {
		out := []Line{}
		base := sierpinskiTriangle(baseLength, order-1)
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

func kochCurve(baseLength float64, order int) []Line {
	l := baseLength * math.Pow(3, float64(order))
	h := math.Sqrt(math.Pow(l, 2) - math.Pow(l/2, 2))
	if order == 0 {
		return []Line{
			{Vec2{0, 0}, Vec2{l, 0}},
			{Vec2{l, 0}, Vec2{1.5 * l, h}},
			{Vec2{1.5 * l, h}, Vec2{2 * l, 0}},
			{Vec2{2 * l, 0}, Vec2{3 * l, 0}},
		}
	} else {
		out := []Line{}
		base := kochCurve(baseLength, order-1)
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

func generateFractal(generator func(float64, int) []Line, baseLength float64, order int) FractalDescription {
	lines := generator(baseLength, order)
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
		order: order,
	}
}

// this would be a nice thing to do in parallel if it ends up being slow
func calculateBoxes(fractal FractalDescription, boxSize float64) Grid {
	rowLen := int(math.Ceil(fractal.size/boxSize))*2 + 2

	grid := Grid{
		buf:     make([]int, rowLen*rowLen),
		rowLen:  rowLen,
		boxSize: boxSize,
		hits:    0,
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

	for _, box := range grid.buf {
		grid.hits += box
	}

	return grid
}

func renderFractal(state *State) {
	color := rl.Color{R: 100, G: 220, B: 30, A: 255}
	view := Matrix{
		state.zoom, 0, state.offset.x,
		0, state.zoom, state.offset.y,
	}
	for _, line := range state.fractal.lines {
		line = line.transform(view)
		rl.DrawLine(int32(line.p1.x), int32(line.p1.y), int32(line.p2.x), int32(line.p2.y), color)
	}
}

func renderBoxes(state *State) {
	lineColor := rl.Color{R: 170, G: 170, B: 220, A: 255}
	highlightColor := rl.Color{R: 220, G: 240, B: 60, A: 255}
	w := float64(rl.GetScreenWidth())
	numLines := int(math.Ceil(w / state.grid.boxSize))
	gridMax := int32(rl.GetScreenWidth())

	for i := range numLines {
		position := float64(i) * state.grid.boxSize
		x := int32(position*state.zoom + state.offset.x)
		y := int32(position*state.zoom + state.offset.y)
		rl.DrawLine(x, 0, x, gridMax, lineColor)
		rl.DrawLine(0, y, gridMax, y, lineColor)
	}

	for i, box := range state.grid.buf {
		x, y := state.grid.coords(i)
		if box != 0 {
			w := state.grid.boxSize * state.zoom
			xPos := int32(w*float64(x) + state.offset.x)
			yPos := int32(w*float64(y) + state.offset.y)
			rl.DrawRectangle(xPos, yPos, int32(w), int32(w), highlightColor)
		}
	}
}

func draw(state *State) {
	if state.showGrid {
		renderBoxes(state)
	}
	if state.showFractal {
		renderFractal(state)
	}
	y := int32(rl.GetScreenHeight())
	c := rl.Color{R: 30, G: 30, B: 80, A: 255}
	rl.DrawText("Arrows - pan", 50, y-50, 30, c)
	rl.DrawText("x/c - zoom", 50, y-100, 30, c)
	rl.DrawText("s/d - scale boxes", 50, y-150, 30, c)
	rl.DrawText("w/e - scale fractal", 50, y-200, 30, c)
	rl.DrawText("t/y - toggle visibility", 50, y-250, 30, c)
	rl.DrawText("space - next fractal", 50, y-300, 30, c)
	rl.DrawText(fmt.Sprintf("Boxes: %d", state.grid.hits), 50, y-380, 30, c)
}

func handleInput(state *State) {
	if rl.IsKeyPressed(rl.KeyE) {
		state.fractal.order += 1
		state.refresh()
	}
	if rl.IsKeyPressed(rl.KeyW) && state.fractal.order > 0 {
		state.fractal.order -= 1
		state.refresh()
	}
	if rl.IsKeyPressed(rl.KeyT) {
		state.showGrid = !state.showGrid
	}
	if rl.IsKeyPressed(rl.KeyY) {
		state.showFractal = !state.showFractal
	}
	if rl.IsKeyPressed(rl.KeyS) {
		state.grid.boxSize *= 2
		state.refresh()
	}
	if rl.IsKeyPressed(rl.KeyD) {
		state.grid.boxSize /= 2
		state.refresh()
	}
	if rl.IsKeyPressed(rl.KeySpace) {
		state.generatorIndex = (state.generatorIndex + 1) % len(fractalGenerators)
		state.refresh()
	}
	if rl.IsKeyDown(rl.KeyLeft) {
		state.offset.x -= float64(rl.GetFrameTime() * 200)
	}
	if rl.IsKeyDown(rl.KeyRight) {
		state.offset.x += float64(rl.GetFrameTime() * 200)
	}
	if rl.IsKeyDown(rl.KeyUp) {
		state.offset.y -= float64(rl.GetFrameTime() * 200)
	}
	if rl.IsKeyDown(rl.KeyDown) {
		state.offset.y += float64(rl.GetFrameTime() * 200)
	}
	if rl.IsKeyDown(rl.KeyX) {
		state.zoom /= math.Pow(2, float64(rl.GetFrameTime()))
	}
	if rl.IsKeyDown(rl.KeyC) {
		state.zoom *= math.Pow(2, float64(rl.GetFrameTime()))
	}
}

func main() {
	rl.SetConfigFlags(rl.FlagWindowResizable)

	rl.InitWindow(800, 450, "Fractal Box Counter")
	defer rl.CloseWindow()

	rl.SetTargetFPS(60)

	var initialBoxLength float64 = 10
	var initialOrder int = 2

	defaultFractal := generateFractal(fractalGenerators[0], initialBoxLength, initialOrder)
	defaultGrid := calculateBoxes(defaultFractal, initialBoxLength)

	state := State{
		fractal:        defaultFractal,
		grid:           defaultGrid,
		zoom:           1,
		offset:         Vec2{0, 0},
		generatorIndex: 0,
		showGrid:       true,
		showFractal:    true,
	}
	state.refresh()

	for !rl.WindowShouldClose() {
		handleInput(&state)

		rl.BeginDrawing()

		rl.ClearBackground(rl.RayWhite)

		draw(&state)

		rl.EndDrawing()
	}
}
