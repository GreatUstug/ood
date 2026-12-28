package main

import (
	"L8/components"
	"L8/domain"
	"L8/ecs"
	"L8/render"
	"L8/systems"
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const (
	screenW          = 780
	screenH          = 770
	maxStepsPerFrame = 30
	zoomStep         = 1.15
	panSpeed         = 10.0
	sampleInterval   = 0.5
)

type Game struct {
	sim         *domain.Simulation
	viewport    render.Viewport
	debug       render.DebugOptions
	history     *render.PopulationHistory
	selected    ecs.Entity
	sampleAccum float64
	paused      bool
	speedMult   float64
	accum       float64
	lastTime    time.Time
	template    int
	mouseX      int
	mouseY      int
}

func NewGame() *Game {
	cfg := domain.DefaultConfig()
	sim := domain.NewSimulation(cfg, rand.New(rand.NewSource(time.Now().UnixNano())))

	for i := 0; i < 40; i++ {
		_, _ = domain.NewPlant(sim.World, cfg, rand.Float64()*cfg.WorldWidth, rand.Float64()*cfg.WorldHeight)
	}
	for i := 0; i < 15; i++ {
		_, _ = domain.NewHerbivore(sim.World, cfg, rand.Float64()*cfg.WorldWidth, rand.Float64()*cfg.WorldHeight)
	}
	for i := 0; i < 5; i++ {
		_, _ = domain.NewPredator(sim.World, cfg, rand.Float64()*cfg.WorldWidth, rand.Float64()*cfg.WorldHeight)
	}
	sim.Index.Rebuild(sim.World)

	return &Game{
		sim:       sim,
		viewport:  render.NewViewport(0, 0, screenW, screenH, cfg),
		history:   render.NewPopulationHistory(300),
		paused:    false,
		speedMult: 1.0,
		lastTime:  time.Now(),
		template:  0,
	}
}

func (g *Game) addEntityAt(wx, wy float64) {
	var e ecs.Entity
	var err error
	switch g.template {
	case 0:
		e, err = domain.NewPlant(g.sim.World, g.sim.Cfg, wx, wy)
	case 1:
		e, err = domain.NewHerbivore(g.sim.World, g.sim.Cfg, wx, wy)
	case 2:
		e, err = domain.NewPredator(g.sim.World, g.sim.Cfg, wx, wy)
	}
	if err != nil {
		return
	}
	pos, ok := ecs.Get[components.Position](g.sim.World, e)
	if ok {
		g.sim.Index.Add(e, pos)
	}
}

func (g *Game) selectEntityAt(wx, wy float64) {
	const r = 15.0
	candidates := g.sim.Index.QueryRadius(g.sim.World, wx, wy, r, 0)
	best := ecs.Entity(0)
	bestDist := math.Inf(1)
	for _, e := range candidates {
		pos, ok := ecs.Get[components.Position](g.sim.World, e)
		if !ok {
			continue
		}
		d := math.Hypot(pos.X-wx, pos.Y-wy)
		if d < bestDist {
			bestDist = d
			best = e
		}
	}
	g.selected = best
}

func (g *Game) updateCamera() {
	mx, my := ebiten.CursorPosition()

	if _, wheel := ebiten.Wheel(); wheel != 0 {
		g.viewport.ZoomAt(float64(mx), float64(my), math.Pow(zoomStep, wheel))
	}

	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) &&
		!inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		g.viewport.Pan(float64(mx-g.mouseX), float64(my-g.mouseY))
	}
	g.mouseX, g.mouseY = mx, my

	var dx, dy float64
	if ebiten.IsKeyPressed(ebiten.KeyA) {
		dx += panSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyD) {
		dx -= panSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyW) {
		dy += panSpeed
	}
	if ebiten.IsKeyPressed(ebiten.KeyS) {
		dy -= panSpeed
	}
	if dx != 0 || dy != 0 {
		g.viewport.Pan(dx, dy)
	}

	if inpututil.IsKeyJustPressed(ebiten.Key0) {
		g.viewport = render.NewViewport(0, 0, screenW, screenH, g.sim.Cfg)
	}
}

func (g *Game) Update() error {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.paused = !g.paused
	}
	if g.paused && inpututil.IsKeyJustPressed(ebiten.KeyRight) {
		systems.Step(g.sim, g.sim.Cfg.DT)
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEqual) {
		g.speedMult *= 2
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyMinus) {
		g.speedMult /= 2
		if g.speedMult < 0.25 {
			g.speedMult = 0.25
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.Key1) {
		g.template = 0
	}
	if inpututil.IsKeyJustPressed(ebiten.Key2) {
		g.template = 1
	}
	if inpututil.IsKeyJustPressed(ebiten.Key3) {
		g.template = 2
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyR) {
		debug := g.debug
		*g = *NewGame()
		g.debug = debug
	}
	g.updateCamera()

	// Добавление организма левой кнопкой.
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) &&
		!ebiten.IsKeyPressed(ebiten.KeyShift) {
		mx, my := ebiten.CursorPosition()
		wx, wy := g.viewport.ScreenToWorld(float64(mx), float64(my))
		if wx >= 0 && wx <= g.sim.Cfg.WorldWidth && wy >= 0 && wy <= g.sim.Cfg.WorldHeight {
			g.addEntityAt(wx, wy)
		}
	}
	// Выбор организма Shift+левая.
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) &&
		ebiten.IsKeyPressed(ebiten.KeyShift) {
		mx, my := ebiten.CursorPosition()
		wx, wy := g.viewport.ScreenToWorld(float64(mx), float64(my))
		g.selectEntityAt(wx, wy)
	}

	if inpututil.IsKeyJustPressed(ebiten.KeyG) {
		g.debug.Grid = !g.debug.Grid
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyF) {
		g.debug.Detect = !g.debug.Detect
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyE) {
		g.debug.Eat = !g.debug.Eat
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyT) {
		g.debug.Flee = !g.debug.Flee
	}

	now := time.Now()
	realDT := now.Sub(g.lastTime).Seconds()
	g.lastTime = now

	if !g.paused {
		g.accum += realDT * g.speedMult

		steps := 0
		for g.accum >= g.sim.Cfg.DT && steps < maxStepsPerFrame {
			systems.Step(g.sim, g.sim.Cfg.DT)
			g.accum -= g.sim.Cfg.DT
			steps++
		}
		if steps == maxStepsPerFrame {
			g.accum = 0
		}

		g.sampleAccum += realDT * g.speedMult
		if g.sampleAccum >= sampleInterval {
			g.sampleAccum -= sampleInterval
			g.history.Add(render.SamplePopulation(g.sim))
		}
	}

	if g.selected != 0 && !ecs.Has[components.Position](g.sim.World, g.selected) {
		g.selected = 0
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{20, 20, 30, 255})

	render.Draw(screen, g.sim, g.viewport)
	render.DrawDebug(screen, g.sim, g.viewport, g.debug)
	render.DrawStats(screen, g.sim)
	render.DrawPopulationGraph(screen, g.history, screenW-320, 8, 312, 120)
	render.DrawSelectedInfo(screen, g.sim, g.selected)

	hint := fmt.Sprintf("Template: %s | Paused: %v | Speed: x%.2f\n"+
		"Space: pause | Right: step | +/-: speed | 1/2/3: template | R: restart | LMB: add | Shift+LMB: select\n"+
		"Wheel: zoom | RMB/WASD: pan | 0: reset view | G/F/E/T: debug",
		templateName(g.template), g.paused, g.speedMult)
	ebitenutil.DebugPrintAt(screen, hint, 8, screenH-56)
}

func templateName(i int) string {
	switch i {
	case 0:
		return "Plant"
	case 1:
		return "Herbivore"
	default:
		return "Predator"
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return screenW, screenH
}

func main() {
	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("ECS Artificial Life Simulator")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
