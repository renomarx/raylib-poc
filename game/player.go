package game

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	gravity   float32 = 25
	jumpForce float32 = 10
	// Should be used to decorrelate the renderer rate of the physical rate
	// fixedDelta   float32 = 1.0 / 60.0
	playerRadius float64 = 0.3
)

type Player struct {
	// world-related
	Pos          rl.Vector3
	Rotation     float32
	CellX, CellY int
	game         *Game

	// attributes
	Dead         bool
	Running      bool
	Punching     bool
	Jumping      bool
	jumpVelocity float32

	// 3d objects
	model   rl.Model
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
		Pos: pos,
	}
}

func (p *Player) Load() {
	// Model
	p.model = rl.LoadModel("art/characters/character-medium.glb")
	p.texture = rl.LoadTexture("art/characters/skins/adventurer.png")
	// materials := unsafe.Slice(playerModel.Materials, playerModel.MaterialCount)
	// for i := range materials {
	// 	rl.SetMaterialTexture(&materials[i], rl.MapDiffuse, playerTexture)
	// }
	p.model.GetMaterials()[1].GetMap(rl.MapDiffuse).Texture = p.texture // Set map diffuse texture on index 1 of materials (specific to Kenney assets)
	p.Rotation = float32(rl.Deg2rad * 90)

	// animations
	p.animCurrentFrame = 0
	p.runAnim = rl.LoadModelAnimations("art/characters/animations/run.glb")
	p.punchAnim = rl.LoadModelAnimations("art/characters/animations/punch.glb")
	p.idleAnim = rl.LoadModelAnimations("art/characters/animations/idle.glb")
	p.jumpAnim = rl.LoadModelAnimations("art/characters/animations/jump.glb")
}

func (p *Player) Update(dt float32) {
	p.move(dt)
	p.run(dt)
	p.punch(dt)
	p.jump(dt)
	p.updateAnimations(dt)
}

func (p *Player) move(dt float32) {
	oldCamPos := p.game.camera.Position  // Store old camera position
	oldCamTarget := p.game.camera.Target // Store old camera target position
	rotSpeed := 0.003
	moveSpeed := 10.0 * dt

	// 1. Lock cursor for mouse look (call rl.DisableCursor() once at init)
	mouseDelta := rl.GetMouseDelta()

	// 2. Yaw & Pitch around the Target (Third-Person style)
	// Yaw: horizontal mouse movement
	rl.CameraYaw(p.game.camera, -mouseDelta.X*float32(rotSpeed), 1)

	// Pitch: vertical mouse movement
	// Use "+mouseDelta.Y" for INVERTED Y-axis (use "-mouseDelta.Y" for standard)
	rl.CameraPitch(p.game.camera, -mouseDelta.Y*float32(rotSpeed), 1, 1, 0)

	// 3. Moving
	// Setting moveInWorldPlane to false would allow flying in the direction you look (CameraFree behavior)
	if rl.IsKeyDown(rl.KeyW) {
		// TODO: decorallate camera movements from the game logic,
		// making it follow the player instead of the player following the camera
		rl.CameraMoveForward(p.game.camera, moveSpeed, 1)
	}
	if rl.IsKeyDown(rl.KeyS) {
		rl.CameraMoveForward(p.game.camera, -moveSpeed, 1)
	}
	if rl.IsKeyDown(rl.KeyD) {
		rl.CameraMoveRight(p.game.camera, moveSpeed, 1)
	}
	if rl.IsKeyDown(rl.KeyA) {
		rl.CameraMoveRight(p.game.camera, -moveSpeed, 1)
	}

	// 4. Zoom (Mouse Wheel moves camera closer/farther from target)
	wheel := rl.GetMouseWheelMove()
	if wheel != 0 {
		rl.CameraMoveToTarget(p.game.camera, -wheel*2.0)
	}

	p.Pos = p.game.camera.Target
	p.Pos.Y = p.Pos.Y - 0.5 // mid-size of the player

	// Player rotation
	playerRot := p.Rotation + rl.Vector2LineAngle(rl.Vector2{X: p.game.camera.Position.X, Y: p.game.camera.Position.Z}, p.GetPos2())
	p.model.Transform = rl.MatrixRotateY(playerRot)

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
			if p.game.mmap.Pixels[y*int(p.game.mmap.Cubicmap.Width)+x].R == 255 && (rl.CheckCollisionCircleRec(playerPos2, float32(playerRadius), rl.NewRectangle(float32(p.game.mmap.Position.X-0.5+float32(x)), float32(p.game.mmap.Position.Z-0.5+float32(y)), 1.0, 1.0))) {
				// Collision detected, reset camera position
				p.game.camera.Position = oldCamPos
				p.game.camera.Target = oldCamTarget
			}
		}
	}

	for _, monster := range p.game.monsters {
		// Monsters collision detection
		if math.Abs(float64(monster.Pos.X-p.Pos.X)) < playerRadius+monsterRadius &&
			math.Abs(float64(monster.Pos.Z-p.Pos.Z)) < playerRadius+monsterRadius &&
			math.Abs(float64(monster.Pos.Y-p.Pos.Y)) < playerRadius+monsterRadius {
			// Collision detected, reset camera position
			p.game.camera.Position = oldCamPos
			p.game.camera.Target = oldCamTarget
		}
	}
}

func (p *Player) GetPos2() rl.Vector2 {
	return rl.NewVector2(p.Pos.X, p.Pos.Z)
}

func (p *Player) run(dt float32) {
	p.Running = rl.IsKeyDown(rl.KeyW) || rl.IsKeyDown(rl.KeyS) || rl.IsKeyDown(rl.KeyA) || rl.IsKeyDown(rl.KeyD)
}

func (p *Player) punch(dt float32) {
	p.Punching = rl.IsKeyDown(rl.KeyR)
}

func (p *Player) jump(dt float32) {
	if rl.IsKeyPressed(rl.KeySpace) && !p.Jumping {
		p.jumpVelocity = jumpForce
		p.Jumping = true
	}

	jumpDelta := p.jumpVelocity * dt
	p.Pos.Y += jumpDelta
	p.jumpVelocity -= gravity * dt

	rl.CameraMoveUp(p.game.camera, jumpDelta)

	if p.Pos.Y <= 0.0 {
		rl.CameraMoveUp(p.game.camera, 0.0-p.Pos.Y)
		p.Pos.Y = 0.0
		p.jumpVelocity = 0.0
		p.Jumping = false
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
	rl.UpdateModelAnimation(p.model, currentAnim, float32(p.animCurrentFrame))
}

func (p *Player) Draw(dt float32) {
	// Draw player with texture
	rl.DrawModel(p.model, p.Pos, 0.2, rl.White)
}

func (p *Player) Unload() {
	rl.UnloadTexture(p.texture) // Unload map texture
	rl.UnloadModel(p.model)     // Unload player model
	rl.UnloadModelAnimations(p.runAnim)
	rl.UnloadModelAnimations(p.idleAnim)
	rl.UnloadModelAnimations(p.punchAnim)
	rl.UnloadModelAnimations(p.jumpAnim)
}
