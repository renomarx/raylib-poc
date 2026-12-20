package game

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game/assets"
)

const (
	gravity   float32 = 25
	jumpForce float32 = 10
	// Should be used to decorrelate the renderer rate of the physical rate
	// fixedDelta   float32 = 1.0 / 60.0
)

type Player struct {
	// world-related
	Pos          rl.Vector3
	Rotation     float32
	Radius       float64
	CellX, CellY int
	game         *Game

	// attributes
	Dead         bool
	Running      bool
	Punching     bool
	Jumping      bool
	jumpVelocity float32

	// 3d objects
	Model   rl.Model
	texture rl.Texture2D
	// animations
	animCurrentFrame int
	runAnim          []rl.ModelAnimation
	punchAnim        []rl.ModelAnimation
	idleAnim         []rl.ModelAnimation
	jumpAnim         []rl.ModelAnimation
}

func NewPlayer(pos rl.Vector3) *Player {
	return &Player{
		Pos:    pos,
		Radius: 0.3,
	}
}

func (p *Player) Load() {
	// Model
	p.Model = assets.LoadModel("art/characters/character-medium.glb")
	p.texture = assets.LoadTexture("art/characters/skins/adventurer.png")
	// materials := unsafe.Slice(playerModel.Materials, playerModel.MaterialCount)
	// for i := range materials {
	// 	rl.SetMaterialTexture(&materials[i], rl.MapDiffuse, playerTexture)
	// }
	p.Model.GetMaterials()[1].GetMap(rl.MapDiffuse).Texture = p.texture // Set map diffuse texture on index 1 of materials (specific to Kenney assets)
	p.Rotation = float32(rl.Deg2rad * 90)

	// animations
	p.animCurrentFrame = 0
	p.runAnim = assets.LoadModelAnimations("art/characters/animations/run.glb")
	p.punchAnim = assets.LoadModelAnimations("art/characters/animations/punch.glb")
	p.idleAnim = assets.LoadModelAnimations("art/characters/animations/idle.glb")
	p.jumpAnim = assets.LoadModelAnimations("art/characters/animations/jump.glb")
}

func (p *Player) Update(dt float32) {
	p.move(dt)
	p.run(dt)
	p.punch(dt)
	p.jump(dt)
	p.updateAnimations(dt)
}

func (p *Player) move(dt float32) {
	oldCamPos := p.game.Camera.GetPosition()  // Store old camera position
	oldCamTarget := p.game.Camera.GetTarget() // Store old camera target position
	rotSpeed := 0.003
	moveSpeed := 10.0 * dt

	// 1. Lock cursor for mouse look (call rl.DisableCursor() once at init)
	mouseDelta := p.game.Input.GetMouseDelta()

	// 2. Yaw & Pitch around the Target (Third-Person style)
	// Yaw: horizontal mouse movement
	if mouseDelta.X != 0 {
		p.game.Camera.Yaw(-mouseDelta.X*float32(rotSpeed), 1)
	}

	// Pitch: vertical mouse movement
	// Use "+mouseDelta.Y" for INVERTED Y-axis (use "-mouseDelta.Y" for standard)
	if mouseDelta.Y != 0 {
		p.game.Camera.Pitch(-mouseDelta.Y*float32(rotSpeed), 1, 1, 0)
	}

	// 3. Moving
	// Setting moveInWorldPlane to false would allow flying in the direction you look (CameraFree behavior)
	if p.game.Input.IsKeyDown(KeyForward) {
		// TODO: decorallate camera movements from the game logic,
		// making it follow the player instead of the player following the camera
		p.game.Camera.MoveForward(moveSpeed, 1)
	}
	if p.game.Input.IsKeyDown(KeyBackward) {
		p.game.Camera.MoveForward(-moveSpeed, 1)
	}
	if p.game.Input.IsKeyDown(KeyRight) {
		p.game.Camera.MoveRight(moveSpeed, 1)
	}
	if p.game.Input.IsKeyDown(KeyLeft) {
		p.game.Camera.MoveRight(-moveSpeed, 1)
	}

	// 4. Zoom (Mouse Wheel moves camera closer/farther from target)
	wheel := rl.GetMouseWheelMove()
	if wheel != 0 {
		p.game.Camera.MoveToTarget(-wheel * 2.0)
	}

	p.Pos = p.game.Camera.GetTarget()
	p.Pos.Y = p.Pos.Y - 0.5 // mid-size of the player

	// Player rotation
	playerRot := p.Rotation + rl.Vector2LineAngle(rl.Vector2{X: p.game.Camera.GetPosition().X, Y: p.game.Camera.GetPosition().Z}, p.GetPos2())
	p.Model.Transform = rl.MatrixRotateY(playerRot)

	p.checkCollisions(dt, oldCamPos, oldCamTarget)
}

func (p *Player) checkCollisions(dt float32, oldCamPos, oldCamTarget rl.Vector3) {
	// Calculating the 2d coords
	playerPos2 := p.GetPos2()

	// Check player collision (we simplify to 2D collision detection)
	p.CellX = (int)(playerPos2.X - p.game.mmap.Position.X + 0.5)
	p.CellY = (int)(playerPos2.Y - p.game.mmap.Position.Z + 0.5)

	// Out-of-limits security check
	if p.CellX < 0 {
		p.CellX = 0
	} else if p.CellX >= int(p.game.mmap.Cubicmap.Width) {
		p.CellX = int(p.game.mmap.Cubicmap.Width) - 1
	}

	if p.CellY < 0 {
		p.CellY = 0
	} else if p.CellY >= int(p.game.mmap.Cubicmap.Height) {
		p.CellY = int(p.game.mmap.Cubicmap.Height) - 1
	}

	// Check map collisions using image data and player position
	// (just check player surrounding cells for collision)
	minYsurrounding := max(p.CellY-2, 0)
	maxYsurrounding := min(p.CellY+2, int(p.game.mmap.Cubicmap.Height))
	minXsurrounding := max(p.CellX-2, 0)
	maxXsurrounding := min(p.CellX+2, int(p.game.mmap.Cubicmap.Width))
	for y := minYsurrounding; y < maxYsurrounding; y++ {
		for x := minXsurrounding; x < maxXsurrounding; x++ {
			// Collision: white pixel, only check R channel
			if p.game.mmap.Pixels[y*int(p.game.mmap.Cubicmap.Width)+x].R == 255 && (rl.CheckCollisionCircleRec(playerPos2, float32(p.Radius), rl.NewRectangle(float32(p.game.mmap.Position.X-0.5+float32(x)), float32(p.game.mmap.Position.Z-0.5+float32(y)), 1.0, 1.0))) {
				// Collision detected, reset camera position
				p.game.Camera.SetPosition(oldCamPos)
				p.game.Camera.SetTarget(oldCamTarget)
			}
		}
	}

	for _, monster := range p.game.monsters {
		// Monsters collision detection
		if math.Abs(float64(monster.Pos.X-p.Pos.X)) < p.Radius+monster.Radius &&
			math.Abs(float64(monster.Pos.Z-p.Pos.Z)) < p.Radius+monster.Radius &&
			math.Abs(float64(monster.Pos.Y-p.Pos.Y)) < p.Radius+monster.Radius {
			// Collision detected, reset camera position
			p.game.Camera.SetPosition(oldCamPos)
			p.game.Camera.SetTarget(oldCamTarget)
		}
	}
}

func (p *Player) GetPos2() rl.Vector2 {
	return rl.NewVector2(p.Pos.X, p.Pos.Z)
}

func (p *Player) run(dt float32) {
	p.Running = p.game.Input.IsKeyDown(rl.KeyW) || p.game.Input.IsKeyDown(rl.KeyS) || p.game.Input.IsKeyDown(rl.KeyA) || p.game.Input.IsKeyDown(rl.KeyD)
}

func (p *Player) punch(dt float32) {
	p.Punching = p.game.Input.IsKeyDown(KeyPunch)
}

func (p *Player) jump(dt float32) {
	if p.game.Input.IsKeyPressed(KeyJump) && !p.Jumping {
		p.jumpVelocity = jumpForce
		p.Jumping = true
	}

	jumpDelta := p.jumpVelocity * dt
	p.Pos.Y += jumpDelta
	p.jumpVelocity -= gravity * dt

	if jumpDelta != 0 {
		p.game.Camera.MoveUp(jumpDelta)

		if p.Pos.Y <= 0.0 {
			p.game.Camera.MoveUp(0.0 - p.Pos.Y)
			p.Pos.Y = 0.0
			p.jumpVelocity = 0.0
			p.Jumping = false
		}
	}
}

func (p *Player) updateAnimations(dt float32) {
	// Animations
	animPlaying := p.idleAnim
	switch {
	case p.Jumping: // must be before running in case of jumping and moving at the same time
		animPlaying = p.jumpAnim
	case p.Running:
		animPlaying = p.runAnim
	case p.Punching:
		animPlaying = p.punchAnim
	}
	// With kenney assets, animations run on index 1
	currentAnim := animPlaying[1]
	p.animCurrentFrame = (p.animCurrentFrame + 1) % int(currentAnim.KeyframeCount)
	rl.UpdateModelAnimation(p.Model, currentAnim, float32(p.animCurrentFrame))
}

func (p *Player) Unload() {
	rl.UnloadTexture(p.texture) // Unload map texture
	rl.UnloadModel(p.Model)     // Unload player model
	rl.UnloadModelAnimations(p.runAnim)
	rl.UnloadModelAnimations(p.idleAnim)
	rl.UnloadModelAnimations(p.punchAnim)
	rl.UnloadModelAnimations(p.jumpAnim)
}
