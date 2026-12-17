package game

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	gravity    float32 = 25
	jumpForce  float32 = 10
	fixedDelta float32 = 1.0 / 60.0
)

type Player struct {
	Pos          Position
	Dead         bool
	Running      bool
	Punching     bool
	Jumping      bool
	grounded     bool
	jumpVelocity float32
}

func NewPlayer(x, y, z float32) *Player {
	return &Player{
		Pos: Position{
			X: x,
			Y: y,
			Z: z,
		},
	}
}

func (p *Player) Update(g *Game) {
	p.run(g)
	p.punch(g)
	p.jump(g)
}

func (p *Player) run(g *Game) {
	p.Running = rl.IsKeyDown(rl.KeyW) || rl.IsKeyDown(rl.KeyS) || rl.IsKeyDown(rl.KeyA) || rl.IsKeyDown(rl.KeyD)
}

func (p *Player) punch(g *Game) {
	p.Punching = rl.IsKeyDown(rl.KeyR)
}

func (p *Player) jump(g *Game) {
	dt := rl.GetFrameTime()
	if rl.IsKeyPressed(rl.KeySpace) && p.grounded {
		p.jumpVelocity = jumpForce
		p.grounded = false
		p.Jumping = true
	}

	jumpDelta := p.jumpVelocity * dt
	p.Pos.Y += jumpDelta
	p.jumpVelocity -= gravity * dt

	rl.CameraMoveUp(g.Camera, jumpDelta)

	if p.Pos.Y <= 0.5 {
		rl.CameraMoveUp(g.Camera, 0.5-p.Pos.Y)
		p.Pos.Y = 0.5
		p.jumpVelocity = 0.0
		p.grounded = true
		p.Jumping = false
	}
}
