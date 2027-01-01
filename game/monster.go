package game

import (
	"math/rand/v2"
	"uuid"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game/assets"
)

type Monster struct {
	// world-related
	id              uuid.UUID
	Pos             rl.Vector3
	Rotation        float32
	initialRotation float32
	Radius          float32
	game            *Game
	randFloat64     func() float64

	// attributes
	Strength    int
	punchChance float32 // Percentage of chance, every second, that the monster punches the player when close to him
	visionRange float32

	// actions
	Dead     bool
	Punching bool

	// 3d objects
	Model            rl.Model
	anims            []rl.ModelAnimation
	animIndex        int
	animCurrentFrame int
}

func NewMonster(pos rl.Vector3, rot float32) *Monster {
	return &Monster{
		id:              uuid.New(),
		randFloat64:     rand.Float64,
		Pos:             pos,
		Rotation:        rot,
		initialRotation: rot,
		Radius:          0.3,
		Strength:        20,
		punchChance:     40, // 40% chances of punching every second when close to the player
		visionRange:     10,
	}
}

func (m *Monster) Load() {
	m.Model = assets.LoadModel("art/monsters/robot.glb")
	// ANIMATIONS
	m.anims = assets.LoadModelAnimations("art/monsters/robot.glb")
	// 0: Robot_Dance
	// 1: Robot_Death
	// 2: Robot_Idle
	// 3: Robot_Jump
	// 4: Robot_No
	// 5: Robot_Punch
	// 6: Robot_Running
	// 7: Robot_Sitting
	// 8: Robot_Standing
	// 9: Robot_ThumbsUp
	// 10: Robot_Walking
	// 11: Robot_WalkJump
	// 12: Robot_Wave
	// 13: Robot_Yes
	m.animIndex = 2
	m.animCurrentFrame = 0
}

func (m *Monster) Update(dt float32) {
	// Monster IA
	m.ia(dt)
	m.updateAnimations(dt)
}

// Monster IA
func (m *Monster) ia(dt float32) {
	if m.Dead {
		return
	}
	pos2d := pos2D(m.Pos)

	if m.isReadyToMove(dt) && m.isPlayerInSight() {
		// Moving towards player
		moveSpeed := 5.0 * dt
		pathToPlayer := astar(pos2d, pos2D(m.game.player.Pos), m)
		if len(pathToPlayer) > 1 {
			// Rotating into wanted direction
			m.Rotation = m.initialRotation + rl.Vector2LineAngle(pos2d, pathToPlayer[1])
			m.Model.Transform = rl.MatrixRotateY(m.Rotation)
			// Moving to direction
			pos2d = pos2d.MoveTowards(pathToPlayer[1], moveSpeed)
			m.Pos = rl.Vector3{X: pos2d.X, Y: m.game.GetMap().GetHeight(pos2d), Z: pos2d.Y}
			// Running
			m.animIndex = 6 // Running
		} else {
			m.animIndex = 0 // Dancing
		}
	} else {
		m.animIndex = 0 // Dancing
	}

	isCloseToPlayer := rl.CheckCollisionCircles(pos2d, m.Radius+0.1, pos2D(m.game.player.Pos), m.game.player.Radius+0.1)

	// Player <-> monster interactions
	if isCloseToPlayer { // slightly extending the radiuses to get punch range
		// Rotating into player's direction
		m.Rotation = m.initialRotation + rl.Vector2LineAngle(pos2d, pos2D(m.game.player.Pos))
		m.Model.Transform = rl.MatrixRotateY(m.Rotation)
	}
	m.getPunched(isCloseToPlayer, dt)
	if m.Dead { // For now, it can only die after being punched - we opt out to avoid starting new actions
		return
	}
	m.punch(isCloseToPlayer, dt)
}

func (m *Monster) isReadyToMove(dt float32) bool {
	return !m.Punching // Add other actions forbidding to move here
}

func (m *Monster) isPlayerInSight() bool {
	// TODO: check obstacles between the monster and the player, using raycast ?
	return rl.Vector3Distance(m.Pos, m.game.player.Pos) < m.visionRange
}

func (m *Monster) getPunched(isCloseToPlayer bool, dt float32) {
	if !isCloseToPlayer {
		return
	}
	// if player is punching the monster, it dies
	if m.game.player.Punching && isPointTargeted(m.game.Camera, m.Pos) {
		m.Dead = true
		m.animIndex = 1 // Die
		m.animCurrentFrame = 0
		return
	}
}

func (m *Monster) punch(isCloseToPlayer bool, dt float32) {
	if !isCloseToPlayer {
		if m.Punching {
			m.stopPunching(dt)
		}
		return
	}
	if !m.Punching {
		r := m.randFloat64()
		if float64(m.punchChance*dt/60) < r { // We divide the chance by the number of fps to get the real chance per second
			// Not punching this time, try again in the next frame
			return
		}
		// Start punching
		m.startPunching(dt)
	}

	// Is punching: still punch until the end of the animation
	m.animIndex = 5

	animPlaying := m.anims[m.animIndex]

	// TODO: we should not use animations index in physical logic,
	// but instead base the animation index on physical logic
	if m.animCurrentFrame == (int(animPlaying.KeyframeCount)-1)/2 { // around the time when the punch is at its maximum
		m.game.player.TakesDamage(dt, m.Strength)
	}
	if m.animCurrentFrame >= int(animPlaying.KeyframeCount)-1 {
		m.stopPunching(dt)
	}
}

func (m *Monster) startPunching(dt float32) {
	m.Punching = true
	m.animIndex = 5
	m.animCurrentFrame = 0
}

func (m *Monster) stopPunching(dt float32) {
	m.Punching = false
	m.animIndex = 0
	m.animCurrentFrame = 0
}

func (m *Monster) PathClear(pos2d rl.Vector2) bool {
	// check collision with map obstacles
	if !m.game.GetMap().IsClear(pos2d) {
		return false
	}
	// check collision with other monsters
	for _, monster := range m.game.monsters {
		if m.id != monster.id && rl.CheckCollisionCircles(pos2d, m.Radius, pos2D(monster.Pos), monster.Radius) {
			// Collision detected, path not clear
			return false
		}
	}

	return true
}

func (m *Monster) IsCloseEnoughToGoal(pos rl.Vector2, goal rl.Vector2) bool {
	return rl.CheckCollisionCircles(pos, float32(m.Radius)+0.1, goal, float32(m.game.player.Radius))
}

func (m *Monster) updateAnimations(dt float32) {
	// Animations
	animPlaying := m.GetCurrentAnim()
	switch {
	case m.Dead:
		m.animCurrentFrame = min(m.animCurrentFrame+1, int(animPlaying.KeyframeCount)-1)
	default:
		m.animCurrentFrame = (m.animCurrentFrame + 1) % int(animPlaying.KeyframeCount)
	}
}

func (m *Monster) GetCurrentAnim() rl.ModelAnimation {
	return m.anims[m.animIndex]
}

func (m *Monster) GetAnimCurrentFrame() int {
	return m.animCurrentFrame
}
