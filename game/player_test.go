package game

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	gomock "github.com/golang/mock/gomock"
	"github.com/renomarx/raylib-poc/lib/assert"
)

func newTestGame(input Input, cam Camera, m Map) *Game {
	game := NewGame()
	game.Input = input
	game.Camera = cam
	game.mmap = m

	return game
}

func TestPlayerUpdate(t *testing.T) {

	dt := float32(0.1)

	t.Run("idle", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.setPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.idleAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: pos.X, Y: pos.Y, Z: pos.Z}, player.Pos)
		assert.Equal(t, false, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("going_forward", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.setPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).Times(1)
		cameraMock.EXPECT().MoveForward(float32(1), uint8(1)).Times(1)
		newPos := rl.NewVector3(1.0, 0, 0)
		cameraMock.EXPECT().GetTarget().Return(newPos).Times(1)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyForward)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: newPos.X, Y: newPos.Y, Z: newPos.Z}, player.Pos)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("going_forward_on_different_ground_level", func(t *testing.T) {
		// TODO: re-activate when player and camera movements simplified
		t.SkipNow()
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.setPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).Times(1)
		cameraMock.EXPECT().GetTarget().Return(pos).Times(1)
		cameraMock.EXPECT().MoveForward(float32(1), uint8(1)).Times(1)
		newPos := rl.NewVector3(1.0, 0, 0)
		cameraMock.EXPECT().GetTarget().Return(newPos).Times(1)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyForward)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(rl.NewVector2(1, 0)).Return(float32(0.5)).Times(1) // going up

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: newPos.X, Y: newPos.Y, Z: newPos.Z}, player.Pos)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("going_backward", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.setPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).Times(1)
		cameraMock.EXPECT().MoveForward(float32(-1), uint8(1)).Times(1)
		newPos := rl.NewVector3(-1.0, 0, 0)
		cameraMock.EXPECT().GetTarget().Return(newPos).Times(1)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyBackward)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: newPos.X, Y: newPos.Y, Z: newPos.Z}, player.Pos)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("going_left", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.setPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).Times(1)
		cameraMock.EXPECT().MoveRight(float32(-1), uint8(1)).Times(1)
		newPos := rl.NewVector3(0.0, 0, -1.0)
		cameraMock.EXPECT().GetTarget().Return(newPos).Times(1)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyLeft)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: newPos.X, Y: newPos.Y, Z: newPos.Z}, player.Pos)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("going_right", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.setPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).Times(1)
		cameraMock.EXPECT().MoveRight(float32(1), uint8(1)).Times(1)
		newPos := rl.NewVector3(0.0, 0, 1.0)
		cameraMock.EXPECT().GetTarget().Return(newPos).Times(1)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyRight)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

		game.setPlayer(player)

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: newPos.X, Y: newPos.Y, Z: newPos.Z}, player.Pos)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("punch", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.punchAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.setPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()

		inputStub.KeysDown = append(inputStub.KeysDown, KeyPunch)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.punchAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, false, player.Running)
		assert.Equal(t, true, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("jump", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.jumpAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.setPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()
		cameraMock.EXPECT().MoveUp(float32(1)).Times(1)

		inputStub.KeysPressed = append(inputStub.KeysPressed, KeyJump)

		m.EXPECT().CheckCollision(player).Return(false).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.jumpAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, 1.0, player.Pos.Y)
		assert.Equal(t, false, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, true, player.Jumping)
	})

	t.Run("jump_loop", func(t *testing.T) {
		// TODO: re-activate when player and camera movements simplified
		t.SkipNow()
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'i', 'd', 'l', 'e'}}}
		player.jumpAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10, Name: [32]uint8{'j', 'u', 'm', 'p'}}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.setPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()

		m.EXPECT().CheckCollision(player).Return(false).AnyTimes()
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		inputStub.KeysPressed = append(inputStub.KeysPressed, KeyJump)

		jumpDeltas := []float32{1, 0.75, 0.5, 0.25, 0, -0.25, -0.5, -0.75, -1}
		for i := range jumpDeltas {
			t.Logf("jump loop %d", i)

			cameraMock.EXPECT().MoveUp(jumpDeltas[i]).Times(1)

			animFrame := float32(i + 1)
			animPlaying := player.jumpAnim[1]
			if i == len(jumpDeltas)-1 { // TODO: for now, last update plays the idle animation instead of the jump one - we must fix that
				animFrame = 1
				animPlaying = player.idleAnim[1]
			}
			animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), animPlaying, animFrame).Times(1)

			player.Update(dt)

			assert.Equal(t, player.Pos.Y, pos.Y+jumpDeltas[i])
			assert.Equal(t, false, player.Running)
			assert.Equal(t, false, player.Punching)
			assert.Equal(t, i < len(jumpDeltas)-1, player.Jumping) // Last update should set Jumping to false
		}
	})

	t.Run("collision_with_map_obstacles", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 0, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.setPlayer(player)

		cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
		cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).Times(1)
		cameraMock.EXPECT().MoveForward(float32(1), uint8(1)).Times(1)
		newPos := rl.NewVector3(1.0, 0, 0)
		cameraMock.EXPECT().GetTarget().Return(newPos).Times(1)

		inputStub.KeysDown = append(inputStub.KeysDown, KeyForward)

		m.EXPECT().CheckCollision(player).Return(true).Times(1)

		cameraMock.EXPECT().SetPosition(cameraPos).Times(1)
		cameraMock.EXPECT().SetTarget(pos).Times(1)
		m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

		player.Update(dt)

		assert.Equal(t, rl.Vector3{X: pos.X, Y: pos.Y, Z: pos.Z}, player.Pos)
		assert.Equal(t, true, player.Running)
		assert.Equal(t, false, player.Punching)
		assert.Equal(t, false, player.Jumping)
	})

	t.Run("collision_with_a_monster", func(t *testing.T) {
		t.Run("collision", func(t *testing.T) {
			ctrl := gomock.NewController(t)

			animatorMock := NewMockAnimator(ctrl)
			pos := rl.NewVector3(0, 0, 0)
			player := NewPlayer(pos)
			player.animator = animatorMock
			player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

			cameraMock := NewMockCamera(ctrl)
			inputStub := &InputStub{}
			m := NewMockMap(ctrl)
			game := newTestGame(inputStub, cameraMock, m)
			game.setPlayer(player)

			monsterPos := rl.NewVector3(0, 0, 1.5) // just close enough to the right to collide with the player
			monster := NewMonster(monsterPos, 0)
			game.addMonster(monster)

			cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
			cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
			cameraMock.EXPECT().GetTarget().Return(pos).Times(1)
			cameraMock.EXPECT().MoveRight(float32(1), uint8(1)).Times(1)
			newPos := rl.NewVector3(0.0, 0, 1.0)
			cameraMock.EXPECT().GetTarget().Return(newPos).Times(1)

			inputStub.KeysDown = append(inputStub.KeysDown, KeyRight)

			m.EXPECT().CheckCollision(player).Return(false).Times(1)
			m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

			cameraMock.EXPECT().SetPosition(cameraPos).Times(1)
			cameraMock.EXPECT().SetTarget(pos).Times(1)

			animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

			player.Update(dt)

			assert.Equal(t, rl.Vector3{X: pos.X, Y: pos.Y, Z: pos.Z}, player.Pos)
			assert.Equal(t, true, player.Running)
			assert.Equal(t, false, player.Punching)
			assert.Equal(t, false, player.Jumping)
		})

		t.Run("no_collision", func(t *testing.T) {
			ctrl := gomock.NewController(t)

			animatorMock := NewMockAnimator(ctrl)
			pos := rl.NewVector3(0, 0, 0)
			player := NewPlayer(pos)
			player.animator = animatorMock
			player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

			cameraMock := NewMockCamera(ctrl)
			inputStub := &InputStub{}
			m := NewMockMap(ctrl)
			game := newTestGame(inputStub, cameraMock, m)
			game.setPlayer(player)

			monsterPos := rl.NewVector3(0, 0, 1.7) // too far to the right to collide with the player
			monster := NewMonster(monsterPos, 0)
			game.addMonster(monster)

			cameraPos := rl.NewVector3(-0.8, 0.5, -0.8)
			cameraMock.EXPECT().GetPosition().Return(cameraPos).AnyTimes()
			cameraMock.EXPECT().GetTarget().Return(pos).Times(1)
			cameraMock.EXPECT().MoveRight(float32(1), uint8(1)).Times(1)
			newPos := rl.NewVector3(0.0, 0, 1.0)
			cameraMock.EXPECT().GetTarget().Return(newPos).Times(1)

			inputStub.KeysDown = append(inputStub.KeysDown, KeyRight)

			m.EXPECT().CheckCollision(player).Return(false).Times(1)
			m.EXPECT().GetHeight(gomock.Any()).Return(float32(0)).AnyTimes() // flat ground

			animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.runAnim[1], float32(1)).Times(1)

			game.setPlayer(player)

			player.Update(dt)

			assert.Equal(t, rl.Vector3{X: newPos.X, Y: newPos.Y, Z: newPos.Z}, player.Pos)
			assert.Equal(t, true, player.Running)
			assert.Equal(t, false, player.Punching)
			assert.Equal(t, false, player.Jumping)
		})
	})

	t.Run("takes_damages_and_dies", func(t *testing.T) {
		ctrl := gomock.NewController(t)

		animatorMock := NewMockAnimator(ctrl)
		pos := rl.NewVector3(0, 1.2, 0)
		player := NewPlayer(pos)
		player.animator = animatorMock
		player.deathAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		cameraMock := NewMockCamera(ctrl)
		inputStub := &InputStub{}
		m := NewMockMap(ctrl)
		game := newTestGame(inputStub, cameraMock, m)
		game.setPlayer(player)

		monsterPos := rl.NewVector3(0, 1.2, 1.6)
		monster := NewMonster(monsterPos, 0)
		game.addMonster(monster)

		// The player takes the damage before it updates
		player.TakesDamage(dt)
		assert.Equal(t, true, player.Dead)
		assert.Equal(t, 0, player.animCurrentFrame)

		// Then, at player update, only the death animation should play
		animatorMock.EXPECT().UpdateModelAnimation(gomock.Any(), player.deathAnim[1], float32(1)).Times(1)
		player.Update(dt)
		assert.Equal(t, true, player.Dead)
	})
}
