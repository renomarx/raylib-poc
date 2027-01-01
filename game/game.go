package game

import (
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game/assets"
)

type Game struct {
	Input    Input
	Running  bool
	Launched bool
	Camera   Camera

	light       *Light
	mmap        Map
	player      *Player
	monsters    []*Monster
	Consumables Consumables

	// Percentage of chance, every second, that a new monster appears in the world
	chanceOfNewMonsterAppearing float32

	randFloat64 func() float64
}

func NewGame() *Game {
	return &Game{
		randFloat64:                 rand.Float64,
		Input:                       &RawInput{},
		Consumables:                 NewConsumables(),
		chanceOfNewMonsterAppearing: 15,
	}
}

func (g *Game) Load(camera *rl.Camera) {
	// CAMERA
	camera.Up = rl.NewVector3(0.0, 1.0, 0.0)
	camera.Fovy = 75.0
	camera.Projection = rl.CameraPerspective
	g.Camera = RawCamera{Camera: camera}

	// LIGHT
	g.light = NewLight(0.6)
	g.light.Load()

	// MAP WORLD
	// m := NewBasicMap()
	terrainSize := rl.NewVector3(64.0, 16.0, 64.0)
	m := NewMapPerlinNoise(terrainSize)
	m.Load(g.light.shader)
	g.setMap(m)

	// PLAYER
	playerInitialPos := m.GetRandomValidPosition()
	cameraInitalPos := playerInitialPos.Add(rl.Vector3{X: 0.8, Y: 1.2, Z: 0.8})
	camera.Position = cameraInitalPos
	camera.Target = playerInitialPos
	player := NewPlayer(camera.Target)
	player.Load()
	g.setPlayer(player)

	// MONSTER
	monster := NewMonster(m.GetRandomValidPosition(), float32(rl.Deg2rad*90))
	monster.Load()
	g.addMonster(monster)

	// CONSUMABLES
	g.Consumables.Generate(100, g.mmap, g.light.shader)
}

func (g *Game) Unload() {
	assets.Unload()
}

func (g *Game) Restart(camera *rl.Camera) {
	// To optimize, we do not unload assets at a restart, re-using those already loaded
	// g.Unload()
	g.reset()
	g.Load(camera)
	g.Start()
}

func (g *Game) Start() {
	g.Running = true
	g.Launched = true
}

func (g *Game) reset() {
	*g = *NewGame()
}

func (g *Game) setPlayer(p *Player) {
	p.game = g
	g.player = p
}

func (g *Game) GetPlayer() *Player {
	return g.player
}

func (g *Game) setMap(m Map) {
	g.mmap = m
}

func (g *Game) GetLight() *Light {
	return g.light
}

func (g *Game) GetMap() Map {
	return g.mmap
}

func (g *Game) addMonster(m *Monster) {
	m.game = g
	g.monsters = append(g.monsters, m)
}

func (g *Game) GetMonsters() []*Monster {
	return g.monsters
}

func (g *Game) Update(dt float32) {
	g.light.Update(dt)
	if g.Input.IsKeyPressed(KeyToggleMenu) {
		g.Running = !g.Running
	}
	if !g.Running {
		return
	}
	g.player.Update(dt)

	// Monsters
	r := g.randFloat64()
	if float64(g.chanceOfNewMonsterAppearing*dt/60) > r { // We divide the chance by the number of fps to get the real chance per second
		// generating new monster
		monster := NewMonster(g.mmap.GetRandomValidPosition(), float32(rl.Deg2rad*90))
		monster.Load()
		g.addMonster(monster)
	}

	for _, monster := range g.monsters {
		monster.Update(dt)
	}
}
