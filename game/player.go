package game

import (
	"log/slog"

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
	Pos             rl.Vector3
	initialRotation float32
	Radius          float32
	game            *Game

	// attributes
	Health     float32
	MaxHealth  float32
	Stamina    float32
	MaxStamina float32
	Bag        *Inventory
	BagIndex   int // cursor index in bag

	// skills
	Endurance *Skill
	Strength  *Skill

	// actions
	Dead              bool
	Running           bool
	Punching          bool
	Jumping           bool
	jumpVelocity      float32
	Grabbing          bool
	grabConsumableIdx int

	// 3d objects
	Model   rl.Model
	texture rl.Texture2D
	// animations
	currentAnim      rl.ModelAnimation
	animCurrentFrame int
	runAnim          []rl.ModelAnimation
	punchAnim        []rl.ModelAnimation
	idleAnim         []rl.ModelAnimation
	jumpAnim         []rl.ModelAnimation
	grabAnim         []rl.ModelAnimation
	deathAnim        []rl.ModelAnimation
}

func NewPlayer(pos rl.Vector3) *Player {
	return &Player{
		Pos:        pos,
		Radius:     0.3,
		Health:     100,
		MaxHealth:  100,
		Stamina:    100,
		MaxStamina: 100,
		Bag:        NewInventory(10),
		BagIndex:   0,
		Endurance:  NewSkill(1),
		Strength:   NewSkill(1),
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
	p.initialRotation = float32(rl.Deg2rad * 90)

	// animations
	p.animCurrentFrame = 0
	p.runAnim = assets.LoadModelAnimations("art/characters/animations/run.glb")
	p.punchAnim = assets.LoadModelAnimations("art/characters/animations/punch.glb")
	p.idleAnim = assets.LoadModelAnimations("art/characters/animations/idle.glb")
	p.jumpAnim = assets.LoadModelAnimations("art/characters/animations/jump.glb")
	p.grabAnim = assets.LoadModelAnimations("art/characters/animations/crouch.glb")
	p.deathAnim = assets.LoadModelAnimations("art/characters/animations/death.glb")
}

func (p *Player) Update(dt float32) {
	p.updatePhysical(dt)
	p.updateAnimations(dt)
}

func (p *Player) updatePhysical(dt float32) {
	if p.Dead {
		return
	}
	p.move(dt)
	p.run(dt)
	p.punch(dt)
	p.jump(dt)
	p.grab(dt)
	p.consume(dt)
	p.updateStaminaAndSkills(dt)
}

func (p *Player) move(dt float32) {
	oldCamPos := p.game.Camera.GetPosition()  // Store old camera position
	oldCamTarget := p.game.Camera.GetTarget() // Store old camera target position
	rotSpeed := 0.003
	// TODO: adapt speed depending on terrain difficulty
	moveSpeed := max(1.0, 10*p.Stamina/p.MaxStamina) * dt
	mouseDelta := p.game.Input.GetMouseDelta()

	// Yaw & Pitch around the Target (Third-Person style)
	// Yaw: horizontal mouse movement
	if mouseDelta.X != 0 {
		p.game.Camera.Yaw(-mouseDelta.X*float32(rotSpeed), 1)
	}

	// Pitch: vertical mouse movement
	// Use "+mouseDelta.Y" for INVERTED Y-axis (use "-mouseDelta.Y" for standard)
	if mouseDelta.Y != 0 {
		p.game.Camera.Pitch(-mouseDelta.Y*float32(rotSpeed), 1, 1, 0)
	}

	// Zoom (Mouse Wheel moves camera closer/farther from target)
	wheel := rl.GetMouseWheelMove()
	if wheel != 0 {
		p.game.Camera.MoveToTarget(-wheel * 2.0)
	}

	// forbid moving when acting
	if p.Punching || p.Grabbing {
		return
	}

	// Moving
	// Setting moveInWorldPlane to false would allow flying in the direction you look (CameraFree behavior)
	if p.game.Input.IsKeyDown(KeyForward) {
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

	camTarget := p.game.Camera.GetTarget()
	pos2d := pos2D(camTarget)
	if !p.Jumping {
		// getting new height level for new position on the map, and updating camera target with
		oldY := camTarget.Y
		newY := p.game.GetMap().GetHeight(pos2d)
		if oldY != newY {
			// p.game.Camera.MoveUp(newY - oldY)
			camTarget.Y = newY
			p.game.Camera.SetTarget(camTarget)
			// updating the height level of the camera position to follow the player
			yDiff := newY - oldY
			camPos := p.game.Camera.GetPosition()
			camPos.Y += yDiff
			p.game.Camera.SetPosition(camPos)
		}
	}

	p.updatePosFromCamTarget()

	// Player rotation
	playerRot := p.initialRotation + rl.Vector2LineAngle(pos2D(p.game.Camera.GetPosition()), pos2D(p.game.Camera.GetTarget()))
	p.Model.Transform = rl.MatrixRotateY(playerRot)

	p.checkCollisions(dt, oldCamPos, oldCamTarget)
}

func (p *Player) checkCollisions(dt float32, oldCamPos, oldCamTarget rl.Vector3) {
	if p.game.GetMap().CheckCollision(p) {
		p.resetOldPos(oldCamPos, oldCamTarget)
	}

	pos2d := pos2D(p.Pos)
	for _, monster := range p.game.monsters {
		// Monsters collision detection
		if rl.CheckCollisionCircles(pos2d, p.Radius, pos2D(monster.Pos), monster.Radius) {
			// Collision detected, reset camera position
			p.resetOldPos(oldCamPos, oldCamTarget)
		}
	}
}

func (p *Player) resetOldPos(oldCamPos, oldCamTarget rl.Vector3) {
	p.game.Camera.SetPosition(oldCamPos)
	p.game.Camera.SetTarget(oldCamTarget)
	p.updatePosFromCamTarget()
}

func (p *Player) updatePosFromCamTarget() {
	p.Pos = p.game.Camera.GetTarget()
}

func (p *Player) run(dt float32) {
	p.Running = p.game.Input.IsKeyDown(rl.KeyW) || p.game.Input.IsKeyDown(rl.KeyS) || p.game.Input.IsKeyDown(rl.KeyA) || p.game.Input.IsKeyDown(rl.KeyD)
}

func (p *Player) punch(dt float32) {
	if p.Jumping || p.Grabbing {
		return
	}
	if p.Stamina < 1 {
		p.Punching = false
		return
	}
	p.Punching = p.game.Input.IsKeyDown(KeyPunch)
}

func (p *Player) TakesDamage(dt float32, damages int) { // TODO: add damages and health instead of instantaneously die
	if p.Dead {
		return
	}
	p.Health -= float32(damages)
	p.Strength.Raise(damages)
	if p.Health <= 0 {
		p.Health = 0
		p.Dead = true
		p.animCurrentFrame = 0
	}
}

func (p *Player) jump(dt float32) {
	if p.game.Input.IsKeyPressed(KeyJump) && !p.Jumping && p.Stamina >= 1 {
		p.jumpVelocity = jumpForce * max(1, p.Stamina/p.MaxStamina)
		p.Jumping = true
		p.animCurrentFrame = 0
	}
	if !p.Jumping {
		return
	}

	jumpDelta := p.jumpVelocity * dt
	p.Pos.Y += jumpDelta
	p.jumpVelocity -= gravity * dt

	ground := p.game.GetMap().GetHeight(pos2D(p.Pos))

	if p.Pos.Y <= ground {
		jumpDelta = jumpDelta + (ground - p.Pos.Y)
		p.jumpVelocity = 0.0
		p.Jumping = false
		p.animCurrentFrame = 0
	}
	p.game.Camera.MoveUp(jumpDelta)
	p.updatePosFromCamTarget()
}

func (p *Player) grab(dt float32) {
	if p.Punching || p.Jumping {
		return
	}
	if !p.Grabbing && p.game.Input.IsKeyPressed(KeyGrab) && !p.Bag.IsFull() {
		p.grabConsumableIdx = p.game.Consumables.DetectConsumable(pos2D(p.Pos), p.Radius, p.game.Camera)
		if p.grabConsumableIdx == -1 {
			return
		}
		// key pressed, inventory not full and consumable in front of us, start grabbing
		p.Grabbing = true
		p.animCurrentFrame = 0
	}
	if !p.Grabbing {
		return
	}

	grabAnim := p.grabAnim[1]
	// TODO: we should not use animations index in physical logic,
	// but instead base the animation index on physical logic
	if p.animCurrentFrame == (int(grabAnim.KeyframeCount)-1)/2 { // around the time when the crouch is at its maximum
		// TODO: grab item
		c, err := p.game.Consumables.RemoveConsumable(pos2D(p.Pos), p.grabConsumableIdx)
		if err != nil {
			slog.Error(err.Error())
			return
		}
		p.Bag.AddConsumable(c)
	}

	if p.animCurrentFrame >= int(grabAnim.KeyframeCount)-1 {
		// Stop grabbing
		p.Grabbing = false
		p.animCurrentFrame = 0
	}
}

func (p *Player) consume(dt float32) {
	// TODO: animate ?
	if p.game.Input.IsKeyPressed(KeyInventoryLeft) {
		p.BagIndex = max(0, p.BagIndex-1)
	}
	if p.game.Input.IsKeyPressed(KeyInventoryRight) {
		p.BagIndex = min(len(p.Bag.Consumables)-1, p.BagIndex+1)
	}
	if p.game.Input.IsKeyPressed(KeyInventoryConsume) {
		c, err := p.Bag.Consume(p.BagIndex)
		if err != nil {
			slog.Error(err.Error())
			return
		}
		c.Affect(p)
	}
}

func (p *Player) updateStaminaAndSkills(dt float32) {
	switch {
	case p.Dead:
	case p.Jumping: // must be before running in case of jumping and moving at the same time
		p.Stamina = max(0, p.Stamina-(0.2-p.Endurance.GetSkillRatio()*0.2))
		p.Endurance.Raise(2)
	case p.Punching:
		p.Stamina = max(0, p.Stamina-(0.4-p.Endurance.GetSkillRatio()*0.4))
		p.Endurance.Raise(4)
		p.Strength.Raise(4)
	case p.Running:
		p.Stamina = max(0, p.Stamina-(0.1-p.Endurance.GetSkillRatio()*0.1))
		p.Endurance.Raise(1)
	default:
		p.Stamina = min(p.MaxStamina, p.Stamina+0.5)
	}
}

func (p *Player) updateAnimations(dt float32) {
	// Animations
	animPlaying := p.idleAnim
	switch {
	case p.Dead:
		animPlaying = p.deathAnim
	case p.Jumping: // must be before running in case of jumping and moving at the same time
		animPlaying = p.jumpAnim
	case p.Punching:
		animPlaying = p.punchAnim
	case p.Grabbing:
		animPlaying = p.grabAnim
	case p.Running:
		animPlaying = p.runAnim
	}
	// With kenney assets, animations run on index 1
	p.currentAnim = animPlaying[1]
	switch {
	case p.Dead:
		p.animCurrentFrame = min(p.animCurrentFrame+1, int(p.currentAnim.KeyframeCount)-2) // plays the animation to the end, no repeat
	case p.Grabbing:
		p.animCurrentFrame = min(p.animCurrentFrame+1, int(p.currentAnim.KeyframeCount)-1) // plays the animation to the end, no repeat
	default:
		p.animCurrentFrame = (p.animCurrentFrame + 1) % int(p.currentAnim.KeyframeCount) // repeat
	}
}

func (p *Player) GetCurrentAnim() rl.ModelAnimation {
	return p.currentAnim
}

func (p *Player) GetAnimCurrentFrame() int {
	return p.animCurrentFrame
}
